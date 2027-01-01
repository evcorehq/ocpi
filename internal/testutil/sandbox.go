// Package testutil starts installs of the engine for the end-to-end tests, and
// lets them and other platforms call each other over TLS.
package testutil

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/ocpi230http"
)

// The names of the platforms. e2e/compose.e2e.yaml has the same ones: in a
// container, each name is the host of the test.
const (
	HostOne   = "one.ocpi.test"
	HostOther = "other.ocpi.test"
	HostPeer  = "peer.ocpi.test"
)

// clientTimeout ends a request to a platform that does not answer.
const clientTimeout = time.Minute

// Sandbox is a certificate authority, and the platforms that trust it. Build it
// with [NewSandbox].
type Sandbox struct {
	// CAFile is the path of the certificate of the authority.
	CAFile string

	authority *x509.Certificate
	key       *ecdsa.PrivateKey
}

// NewSandbox makes a certificate authority for one test.
func NewSandbox(t *testing.T) *Sandbox {
	t.Helper()

	const readable = 0o644

	key := must[*ecdsa.PrivateKey](t)(
		ecdsa.GenerateKey(elliptic.P256(), rand.Reader),
	)
	template := certificate("test authority")
	template.IsCA = true
	template.BasicConstraintsValid = true
	template.KeyUsage = x509.KeyUsageCertSign

	raw := must[[]byte](t)(x509.CreateCertificate(
		rand.Reader, template, template, key.Public(), key,
	))
	file := filepath.Join(t.TempDir(), "ca.pem")

	err := os.WriteFile(file, pem.EncodeToMemory(
		&pem.Block{Type: "CERTIFICATE", Headers: nil, Bytes: raw},
	), readable)
	if err != nil {
		t.Fatal(err)
	}

	return &Sandbox{
		CAFile:    file,
		authority: must[*x509.Certificate](t)(x509.ParseCertificate(raw)),
		key:       key,
	}
}

// Front is the public address of a platform. It ends TLS, and keeps the
// credentials tokens that other platforms send.
type Front struct {
	// URL has the host and the port, without a path.
	URL string

	handler http.Handler
	mutex   sync.Mutex
	tokens  []string
}

// Open opens a public address for the host. [Front.Serve] gives it the handler.
func (s *Sandbox) Open(t *testing.T, host string) *Front {
	t.Helper()

	key := must[*ecdsa.PrivateKey](t)(
		ecdsa.GenerateKey(elliptic.P256(), rand.Reader),
	)
	template := certificate(host)
	template.DNSNames = []string{host}
	raw := must[[]byte](t)(x509.CreateCertificate(
		rand.Reader, template, s.authority, key.Public(), s.key,
	))

	// All addresses: a container calls the host by the address of its bridge.
	listener := must[net.Listener](t)(
		new(net.ListenConfig).Listen(t.Context(), "tcp", ":0"),
	)
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	front := &Front{URL: "https://" + net.JoinHostPort(host, port)}
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	server := &http.Server{
		Handler: front, ReadHeaderTimeout: time.Minute,
		ErrorLog: slog.NewLogLogger(
			slog.DiscardHandler, slog.LevelDebug,
		),
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			Certificates: []tls.Certificate{{
				Certificate: [][]byte{raw}, PrivateKey: key,
			}},
		},
	}

	go func() { _ = server.ServeTLS(listener, "", "") }()

	t.Cleanup(func() { _ = server.Close() })

	return front
}

// Serve sets the handler behind the address. Call it before the first request.
func (f *Front) Serve(handler http.Handler) { f.handler = handler }

// ServeHTTP keeps the token, and passes the request on.
func (f *Front) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	token, err := ocpi230http.ParseAuthorization(request.Header)
	if err == nil {
		f.mutex.Lock()

		if !slices.Contains(f.tokens, token.Value()) {
			f.tokens = append(f.tokens, token.Value())
		}

		f.mutex.Unlock()
	}

	f.handler.ServeHTTP(writer, request)
}

// Tokens returns every token that came in, the first one first.
func (f *Front) Tokens() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return slices.Clone(f.tokens)
}

// Client returns a client that trusts the authority, and finds every platform
// on this host.
func (s *Sandbox) Client() *http.Client {
	roots := x509.NewCertPool()
	roots.AddCert(s.authority)

	//nolint:exhaustruct_v5 // the other fields keep their defaults
	return &http.Client{Timeout: clientTimeout, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12, RootCAs: roots,
		},
		DialContext: func(
			ctx context.Context, network, address string,
		) (net.Conn, error) {
			_, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("dial %s: %w", address, err)
			}

			return new(net.Dialer).DialContext(
				ctx, network, net.JoinHostPort("127.0.0.1", port),
			)
		},
	}}
}

func certificate(name string) *x509.Certificate {
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	return &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
}

// must returns value, or stops the test.
func must[T any](t *testing.T) func(value T, err error) T {
	t.Helper()

	return func(value T, err error) T {
		t.Helper()

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}
