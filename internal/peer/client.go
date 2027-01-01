package peer

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"
)

// The limits of a call.
const (
	readTimeout = 10 * time.Second
	// ChangeTimeout is the time for a POST, a PUT or a DELETE. It is longer,
	// because the other platform calls us before it answers.
	ChangeTimeout = 60 * time.Second

	maxAnswer  = 1 << 20
	maxHeaders = 1 << 16
)

var errRedirect = errors.New("the answer is a redirect")

// Config has the settings of a [Client].
type Config struct {
	// RootCAs are the certificate authorities that the client trusts. Nil means
	// those of the system.
	RootCAs *x509.CertPool
	// AllowPrivateAddresses lets the client call an address of our own network.
	AllowPrivateAddresses bool
}

// Client calls other platforms. Build it with [New]. It is safe for concurrent
// use.
type Client struct{ http *http.Client }

// New returns a client. It uses no proxy, because the check of the address
// needs a direct connection.
func New(config Config) Client {
	//nolint:exhaustruct_v5 // the other fields keep their defaults
	dialer := &net.Dialer{
		Timeout: readTimeout,
		// Control gets the address after the DNS lookup.
		Control: func(_, address string, _ syscall.RawConn) error {
			return CheckAddress(address, config.AllowPrivateAddresses)
		},
	}

	//nolint:exhaustruct_v5 // the other fields keep their defaults
	transport := &http.Transport{
		DialContext: dialer.DialContext,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12, RootCAs: config.RootCAs,
		},
		// The core calls a platform too rarely to keep a connection.
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: maxHeaders,
	}

	//nolint:exhaustruct_v5 // each call has its own deadline
	return Client{http: &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errRedirect
		},
	}}
}
