//go:build !unit && !functional

package ocpiserver_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/ocpiserver"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicontract"
	"github.com/evcorehq/testkit/testdb"
)

//nolint:gosec // tokens of the tests
const (
	publicURL       = "https://ocpi.example"
	versionsPath    = "/ocpi/versions"
	detailsPath     = "/ocpi/2.3.0"
	credentialsPath = "/ocpi/2.3.0/credentials"

	// The tokens of a platform that is pending, and of one that is registered.
	waiting = "credentials-token-a"
	known   = "token-of-a-registered-platform"

	theirToken = "credentials-token-b"

	requestIDHeader     = "X-Request-ID"
	correlationIDHeader = "X-Correlation-ID"
)

// credentialsJSON returns the credentials of a platform with the versions URL.
func credentialsJSON(versionsURL string) string {
	return strings.Replace(good, "PLATFORM/versions", versionsURL, once)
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

// core is a core with a database of its own, and another platform that it can
// call.
type core struct {
	handler  http.Handler
	store    *postgres.Store
	database *sql.DB
	// platform is the versions URL of the other platform.
	platform string
}

// newCore returns a core with one pending and one registered platform.
func newCore(t *testing.T) core {
	t.Helper()

	database := testdb.Pool(t)
	sealer := must[tokens.Sealer](t)(tokens.NewSealer([tokens.KeySize]byte{}))
	store := postgres.New(database, sealer)
	server := platformServer(t)

	trusted, isTransport := server.Client().Transport.(*http.Transport)
	if !isTransport {
		t.Fatal("the test server has no *http.Transport")
	}

	client := peer.New(peer.Config{
		RootCAs:               trusted.TLSClientConfig.RootCAs,
		AllowPrivateAddresses: true,
	})

	handler := must[*ocpiserver.Server](t)(ocpiserver.New(ocpiserver.Config{
		Credentials: handshake.NewReceiver(
			store, client,
			must[ocpi230types.URL](t)(ocpiserver.VersionsURL(publicURL)),
			rand.Reader,
		),
		PublicURL: publicURL,
		Modules: []ocpicontract.ModuleInterface{
			{Identifier: "locations", Role: "SENDER", URL: "http://a"},
			{Identifier: "nltnm-tokens", Role: "RECEIVER", URL: "http://b"},
		},
		Log: slog.New(slog.DiscardHandler),
		Now: time.Now,
	}))

	made := core{
		handler: handler, store: store, database: database,
		platform: server.URL + "/versions",
	}
	made.add(t)

	return made
}

// add sets our own role and adds the two platforms.
func (c core) add(t *testing.T) {
	t.Helper()

	theirs := must[ocpi230http.Decoded[ocpi230http.Credentials]](t)(
		ocpi230http.Decode[ocpi230http.Credentials](
			json.RawMessage(credentialsJSON(c.platform)),
		),
	).Value

	err := c.store.SetOwnRoles(t.Context(), theirs.Roles)
	if err != nil {
		t.Fatal(err)
	}

	must[registry.Connection](t)(
		c.store.AddReceiver(t.Context(), hashOf(t, waiting)),
	)

	added := must[registry.Connection](t)(
		c.store.AddReceiver(t.Context(), hashOf(t, known)),
	)

	err = c.store.Register(t.Context(), registry.Registration{
		ConnectionID: added.ID, Used: hashOf(t, known), Platform: theirs,
		Version: ocpi230http.VersionNumber230, Endpoints: nil,
		Incoming: hashOf(t, known),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func hashOf(t *testing.T, token string) registry.TokenHash {
	t.Helper()

	return tokens.Hash(must[ocpi230http.CredentialsToken](t)(
		ocpi230http.NewCredentialsToken(token),
	))
}

// platformServer serves the versions of another platform. Each path has one
// fault, but /versions and /together. The latter answers when two requests have
// arrived.
func platformServer(t *testing.T) *httptest.Server {
	t.Helper()

	const credentials = `{"version":"2.3.0","endpoints":[{"identifier":` +
		`"credentials","role":"SENDER","url":"https://$HOST/credentials"}]}`

	wait := barrier()

	data := map[string]string{
		"/together": `[{"version":"2.3.0","url":"https://$HOST/details"}]`,
		"/versions": `[{"version":"2.3.0","url":"https://$HOST/details"}]`,
		"/details":  credentials,
		"/old":      `[{"version":"2.2.1","url":"https://$HOST/details"}]`,
		"/empty":    `[{"version":"2.3.0","url":"https://$HOST/nothing"}]`,
		"/nothing": strings.Replace(
			credentials, `"credentials"`, `"locations"`, once,
		),
	}

	server := httptest.NewTLSServer(http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			content, isFound := data[request.URL.Path]
			if !isFound {
				http.NotFound(writer, request)

				return
			}

			if request.URL.Path == "/together" {
				wait(request.Context())
			}

			header := writer.Header()
			header.Set("Content-Type", "application/json")
			header.Set(requestIDHeader, request.Header.Get(requestIDHeader))
			header.Set(
				correlationIDHeader, request.Header.Get(correlationIDHeader),
			)

			//nolint:gosec // the client of the test shows no HTML
			_, _ = io.WriteString(writer, `{"status_code":1000,"data":`+
				strings.ReplaceAll(content, "$HOST", request.Host)+
				`,"timestamp":"2027-01-01T00:00:00Z"}`)
		},
	))
	t.Cleanup(server.Close)

	return server
}

// barrier returns a function that waits until two callers have called it, or
// until the request of the caller ends.
func barrier() func(ctx context.Context) {
	var arrived atomic.Int32

	together := make(chan struct{})

	return func(ctx context.Context) {
		if arrived.Add(once) == both {
			close(together)
		}

		select {
		case <-together:
		case <-ctx.Done():
		}
	}
}

// newRequest returns a valid request with the token.
func newRequest(
	ctx context.Context, method, path, token, body string,
) *http.Request {
	request := httptest.NewRequestWithContext(
		ctx, method, path, strings.NewReader(body),
	)
	request.Header.Set("Authorization",
		"Token "+base64.StdEncoding.EncodeToString([]byte(token)))
	request.Header.Set(requestIDHeader, "request-1")
	request.Header.Set(correlationIDHeader, "correlation-1")
	request.Header.Set("Content-Type", "application/json")

	return request
}

// send returns the answer of the core, and checks what every answer has.
func (c core) send(
	t *testing.T, request *http.Request,
) (*httptest.ResponseRecorder, ocpi230http.Response) {
	t.Helper()

	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)

	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("the answer has Cache-Control %q, want no-store", got)
	}

	body, err := ocpi230http.ParseResponse(recorder.Body.Bytes())
	if err != nil {
		t.Errorf("the answer is not an OCPI response: %v", err)
	}

	wantID(t, request, recorder, requestIDHeader)
	wantID(t, request, recorder, correlationIDHeader)

	for name := range recorder.Header() {
		if strings.HasPrefix(name, "Ocpi-") {
			t.Errorf("the answer has the header %s", name)
		}
	}

	return recorder, body
}

// wantID checks that the answer repeats the message ID, or has a new one.
func wantID(
	t *testing.T,
	request *http.Request,
	recorder *httptest.ResponseRecorder,
	name string,
) {
	t.Helper()

	want, got := request.Header.Get(name), recorder.Header().Get(name)
	if got == "" || (want != "" && got != want) {
		t.Errorf("the answer has %s %q, want %q", name, got, want)
	}
}
