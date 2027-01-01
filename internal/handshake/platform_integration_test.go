//go:build !unit && !functional

package handshake_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

const (
	versionsPath    = "/versions"
	credentialsPath = "/credentials"
	// movedPath is a second versions endpoint, with endpoints of its own.
	movedPath        = "/moved"
	movedCredentials = "/new/credentials"

	// success is the start of an answer.
	success = `{"status_code":1000,`
)

// platform is another platform that accepts our credentials. Its field answer
// can replace the answers of its credentials endpoint.
type platform struct {
	versionsURL ocpi230types.URL
	// received has the token of each of our credentials.
	received []string
	methods  []string
	answer   func(writer http.ResponseWriter, request *http.Request)
}

func newPlatform(t *testing.T) *platform {
	t.Helper()

	made := new(platform)
	server := httptest.NewTLSServer(made)
	t.Cleanup(server.Close)

	made.versionsURL = must[ocpi230types.URL](t)(
		ocpi230types.NewURL(server.URL + versionsPath),
	)

	return made
}

// ServeHTTP answers as the spec says, but for answer.
func (p *platform) ServeHTTP(
	writer http.ResponseWriter, request *http.Request,
) {
	switch request.URL.Path {
	case versionsPath:
		respond(writer, request, success+
			`"data":[{"version":"2.3.0","url":"https://$HOST/details"}],`)
	case movedPath:
		respond(writer, request, success+
			`"data":[{"version":"2.3.0","url":"https://$HOST/new/details"}],`)
	case "/new/details":
		respond(writer, request, success+
			`"data":{"version":"2.3.0","endpoints":[{"identifier":`+
			`"credentials","role":"SENDER",`+
			`"url":"https://$HOST`+movedCredentials+`"}]},`)
	case credentialsPath, movedCredentials:
		p.serveCredentials(writer, request)
	default:
		respond(writer, request, success+
			`"data":{"version":"2.3.0","endpoints":[{"identifier":`+
			`"credentials","role":"SENDER",`+
			`"url":"https://$HOST/credentials"}]},`)
	}
}

func (p *platform) serveCredentials(
	writer http.ResponseWriter, request *http.Request,
) {
	body, _ := io.ReadAll(request.Body)
	p.methods = append(p.methods, request.Method)

	sent, err := ocpi230http.Decode[ocpi230http.Credentials](body)
	if err == nil {
		p.received = append(p.received, sent.Value.Token.Value())
	}

	if p.answer != nil {
		p.answer(writer, request)

		return
	}

	accept(writer, request)
}

// accept answers with the credentials of the platform.
func accept(writer http.ResponseWriter, request *http.Request) {
	acceptWith(versionsPath)(writer, request)
}

// acceptWith returns an answer with the path of a versions endpoint.
func acceptWith(path string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		respond(writer, request, success+`"data":{`+
			`"token":"`+tokenC+`","url":"https://$HOST`+path+`","roles":[{`+
			`"role":"CPO","party_id":"TNM","country_code":"NL",`+
			`"business_details":{"name":"A"}}]},`)
	}
}

// refuse answers with an error.
func refuse(writer http.ResponseWriter, request *http.Request) {
	respond(writer, request, `{"status_code":3001,`)
}

// lose closes the connection without an answer.
func lose(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

// respond writes the start of a body and its timestamp. $HOST is the address of
// the platform.
func respond(
	writer http.ResponseWriter, request *http.Request, start string,
) {
	header := writer.Header()
	header.Set("Content-Type", "application/json")

	for _, name := range []string{"X-Request-ID", "X-Correlation-ID"} {
		header.Set(name, request.Header.Get(name))
	}

	//nolint:gosec // the client of the test shows no HTML
	_, _ = io.WriteString(writer, strings.ReplaceAll(
		start, "$HOST", request.Host,
	)+`"timestamp":"2027-01-01T00:00:00Z"}`)
}

// list returns every connection.
func (c core) list(t *testing.T) []registry.Connection {
	t.Helper()

	const all = 100

	var start registry.Position

	return must[[]registry.Connection](t)(
		c.store.List(t.Context(), start, all),
	)
}

// wantNoConnection checks that nothing is left of a connection.
func (c core) wantNoConnection(t *testing.T) {
	t.Helper()

	for _, left := range c.list(t) {
		t.Errorf("the connection %+v is left", left)
	}
}

// registerWith registers the core with the platform.
func (c core) registerWith(
	t *testing.T, platform *platform,
) registry.Connection {
	t.Helper()

	return must[registry.Connection](t)(c.sender.Register(
		t.Context(), platform.versionsURL, tokenOf(t, tokenA),
	))
}

// works reports whether our token opens a connection.
func (c core) works(t *testing.T, token string) bool {
	t.Helper()

	_, err := c.store.ByToken(t.Context(), hashOf(t, token))

	return err == nil
}
