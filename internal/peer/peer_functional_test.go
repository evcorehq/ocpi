//go:build !unit && !integration

package peer_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

//nolint:gosec // tokens of the tests
const (
	theirToken = "token-of-the-platform"
	ourToken   = "our-new-token"
	// inBase64 is theirToken in the Authorization header.
	inBase64 = "Token dG9rZW4tb2YtdGhlLXBsYXRmb3Jt"

	versionsPath    = "/versions"
	detailsPath     = "/2.3.0"
	credentialsPath = "/2.3.0/credentials"

	requestID     = "X-Request-ID"
	correlationID = "X-Correlation-ID"

	// https and plainHTTP are the two schemes of a URL.
	https     = "https"
	plainHTTP = "http"

	// wantError is the message of a test that got another error.
	wantError = "error %v, want %v"

	// hostMark is the address of the server in an answer.
	hostMark = "$HOST"

	// get starts the text of a request.
	get = "GET "

	// once replaces only the first text.
	once = 1

	// shortWait is the deadline of a call that gets no answer.
	shortWait = 50 * time.Millisecond

	// limit is the maximum size of an answer: 1 MiB.
	limit = 1 << 20

	goodVersions = `[{"version":"2.1.1","url":"https://$HOST/2.1.1"},` +
		`{"version":"2.3.0","url":"https://$HOST/2.3.0"}]`
	goodDetails = `{"version":"2.3.0","endpoints":[` +
		`{"identifier":"locations","role":"RECEIVER",` +
		`"url":"https://$HOST/2.3.0/locations"},` +
		`{"identifier":"credentials","role":"RECEIVER",` +
		`"url":"https://$HOST/2.3.0/credentials"}]}`
	goodCredentials = `{"token":"new-token-of-the-platform",` +
		`"url":"https://$HOST/versions","roles":[{"role":"CPO",` +
		`"party_id":"TNM","country_code":"NL",` +
		`"business_details":{"name":"The platform"}}]}`
)

// platform is another platform that answers each path with fixed data.
type platform struct {
	// data is the data field of each path. $HOST is the address of the server.
	data map[string]string
	// answer replaces the whole answer of a path.
	answer map[string]http.HandlerFunc

	requests []*http.Request
	bodies   []string
}

func (p *platform) ServeHTTP(
	writer http.ResponseWriter, request *http.Request,
) {
	body, _ := io.ReadAll(request.Body)
	p.requests = append(p.requests, request)
	p.bodies = append(p.bodies, string(body))

	if answer := p.answer[request.URL.Path]; answer != nil {
		answer(writer, request)

		return
	}

	succeed(writer, request, p.data[request.URL.Path])
}

// succeed answers with HTTP 200 and OCPI 1000.
func succeed(writer http.ResponseWriter, request *http.Request, data string) {
	respond(writer, request, http.StatusOK, `{"status_code":1000,"data":`+
		strings.ReplaceAll(data, hostMark, request.Host)+
		`,"timestamp":"2027-01-01T00:00:00Z"}`)
}

// respond answers with the message IDs of the request.
func respond(
	writer http.ResponseWriter, request *http.Request, status int, body string,
) {
	header := writer.Header()
	header.Set("Content-Type", "application/json")
	header.Set(requestID, request.Header.Get(requestID))
	header.Set(correlationID, request.Header.Get(correlationID))
	writer.WriteHeader(status)

	//nolint:gosec // the client of the test shows no HTML
	_, _ = io.WriteString(writer, body)
}

// good returns a platform that answers as the spec says.
func good() *platform {
	return &platform{
		data: map[string]string{
			versionsPath:    goodVersions,
			detailsPath:     goodDetails,
			credentialsPath: goodCredentials,
		},
		answer:   map[string]http.HandlerFunc{},
		requests: nil,
		bodies:   nil,
	}
}

// start serves the platform, and returns a client that trusts it.
func start(t *testing.T, platform http.Handler) (peer.Client, string) {
	t.Helper()

	server := httptest.NewTLSServer(platform)
	t.Cleanup(server.Close)

	transport, isTransport := server.Client().Transport.(*http.Transport)
	if !isTransport {
		t.Fatal("the test server has no *http.Transport")
	}

	return peer.New(peer.Config{
		RootCAs:               transport.TLSClientConfig.RootCAs,
		AllowPrivateAddresses: true,
	}), server.URL
}

func urlOf(t *testing.T, text string) ocpi230types.URL {
	t.Helper()

	url, err := ocpi230types.NewURL(text)
	if err != nil {
		t.Fatal(err)
	}

	return url
}

// theirs returns the token that the platform gave us.
func theirs(t *testing.T) ocpi230http.CredentialsToken {
	t.Helper()

	token, err := ocpi230http.NewCredentialsToken(theirToken)
	if err != nil {
		t.Fatal(err)
	}

	return token
}

// ours returns our own credentials.
func ours(t *testing.T) ocpi230http.Credentials {
	t.Helper()

	return credentialsOf(t, strings.NewReplacer(
		hostMark, "ocpi.example", "new-token-of-the-platform", ourToken,
	).Replace(goodCredentials))
}

func credentialsOf(t *testing.T, text string) ocpi230http.Credentials {
	t.Helper()

	decoded, err := ocpi230http.Decode[ocpi230http.Credentials](
		json.RawMessage(text),
	)
	if err != nil {
		t.Fatal(err)
	}

	return decoded.Value
}

// Discover sends two GET requests with the token in Base64. "These headers
// SHALL NOT be used with the modules Versions and Credentials" (OCPI 2.3.0
// Edition 2, Transport and format, Message Routing Headers).
func TestDiscover(t *testing.T) {
	t.Parallel()

	platform := good()
	client, host := start(t, platform)

	got, err := client.Discover(
		t.Context(), urlOf(t, host+versionsPath), theirs(t),
	)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	want := peer.Details{
		Versions:    urlOf(t, host+versionsPath),
		Credentials: urlOf(t, host+credentialsPath),
		Endpoints: []ocpi230http.Endpoint{{
			Identifier: ocpi230http.ModuleIDLocations,
			Role:       ocpi230http.InterfaceRoleReceiver,
			Url:        urlOf(t, host+"/2.3.0/locations"),
		}, {
			Identifier: ocpi230http.ModuleIDCredentials,
			Role:       ocpi230http.InterfaceRoleReceiver,
			Url:        urlOf(t, host+credentialsPath),
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Discover = %v, want %v", got, want)
	}

	wantRequests(t, platform, get+versionsPath, get+detailsPath)
}

// wantRequests checks the requests that the platform got, and their headers.
func wantRequests(t *testing.T, platform *platform, want ...string) {
	t.Helper()

	got := make([]string, len(platform.requests))
	seen := map[string]bool{"": true}

	for index, request := range platform.requests {
		got[index] = request.Method + " " + request.URL.Path

		if sent := request.Header.Get("Authorization"); sent != inBase64 {
			t.Errorf("Authorization is %q", sent)
		}

		wantNewID(t, seen, request.Header.Get(requestID))
		wantNewID(t, seen, request.Header.Get(correlationID))
		wantNoParties(t, request.Header)
	}

	if !slices.Equal(got, want) {
		t.Errorf("requests %v, want %v", got, want)
	}
}

// wantNewID checks that no request before had the message ID.
func wantNewID(t *testing.T, seen map[string]bool, messageID string) {
	t.Helper()

	if seen[messageID] {
		t.Errorf("the message ID %q is not new", messageID)
	}

	seen[messageID] = true
}

func wantNoParties(t *testing.T, header http.Header) {
	t.Helper()

	for name := range header {
		if strings.HasPrefix(name, "Ocpi-") {
			t.Errorf("the request has the header %s", name)
		}
	}
}

// Each fault of the other platform has its own error, because each one gives
// another OCPI status code to a platform that registers.
func TestDiscover_Refuses(t *testing.T) {
	t.Parallel()

	for name, test := range faults() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			platform := good()
			platform.data[test.path] = test.data
			platform.answer[test.path] = test.answer
			client, host := start(t, platform)

			_, err := client.Discover(t.Context(),
				urlOf(t, host+versionsPath), theirs(t))
			if !errors.Is(err, test.want) {
				t.Errorf(wantError, err, test.want)
			}
		})
	}
}

// fault is a wrong answer of the other platform.
type fault struct {
	path string
	data string
	// answer replaces the data.
	answer http.HandlerFunc
	want   error
}

func faults() map[string]fault {
	return map[string]fault{
		"no 2.3.0": {
			versionsPath, `[{"version":"2.2.1","url":"https://$HOST/x"}]`, nil,
			peer.ErrVersion,
		},
		"no version": {versionsPath, `[]`, nil, peer.ErrVersion},
		"no credentials": {
			detailsPath, `{"version":"2.3.0","endpoints":[{"identifier":` +
				`"locations","role":"SENDER","url":"https://$HOST/x"}]}`, nil,
			peer.ErrEndpoints,
		},
		"details of another version": {
			detailsPath, strings.Replace(goodDetails, "2.3.0", "2.2.1", once),
			nil, peer.ErrNoAnswer,
		},
		"an http URL in the versions": {
			versionsPath, `[{"version":"2.3.0","url":"http://$HOST/2.3.0"}]`,
			nil, peer.ErrNoAnswer,
		},
		"an http URL in the details": {
			detailsPath, strings.Replace(goodDetails, https, plainHTTP, once),
			nil, peer.ErrNoAnswer,
		},
		"the versions are no list": {versionsPath, `{}`, nil, peer.ErrNoAnswer},
		"the details are no object": {
			detailsPath, `[]`, nil, peer.ErrNoAnswer,
		},
		"HTML": {
			versionsPath, "", html, peer.ErrNoAnswer,
		},
		"an answer of 1 MiB and one byte": {
			versionsPath, goodVersions + strings.Repeat(" ", limit), nil,
			peer.ErrNoAnswer,
		},
		"an error": {
			versionsPath, "", refuse, peer.ErrRefused,
		},
	}
}

func redirect(writer http.ResponseWriter, request *http.Request) {
	http.Redirect(writer, request, "/elsewhere", http.StatusFound)
}

func html(writer http.ResponseWriter, request *http.Request) {
	respond(writer, request, http.StatusOK, "<html></html>")
}

// refuse answers with HTTP 401 and OCPI 2000.
func refuse(writer http.ResponseWriter, request *http.Request) {
	respond(writer, request, http.StatusUnauthorized,
		`{"status_code":2000,"status_message":"no",`+
			`"timestamp":"2027-01-01T00:00:00Z"}`)
}

// An http URL gets no request, because it would show the token.
func TestDiscover_NeedsHTTPS(t *testing.T) {
	t.Parallel()

	platform := good()
	client, host := start(t, platform)

	_, err := client.Discover(t.Context(),
		urlOf(t, strings.Replace(host, https, plainHTTP, once)+versionsPath),
		theirs(t))
	if !errors.Is(err, peer.ErrNoAnswer) {
		t.Errorf(wantError, err, peer.ErrNoAnswer)
	}

	wantRequests(t, platform)
}

// A platform that never answers does not stop the core.
func TestDiscover_Deadline(t *testing.T) {
	t.Parallel()

	platform := good()
	platform.answer[versionsPath] = func(
		_ http.ResponseWriter, request *http.Request,
	) {
		<-request.Context().Done()
	}
	client, host := start(t, platform)

	ctx, cancel := context.WithTimeout(t.Context(), shortWait)
	defer cancel()

	_, err := client.Discover(
		ctx, urlOf(t, host+versionsPath), theirs(t),
	)
	if !errors.Is(err, peer.ErrNoAnswer) {
		t.Fatalf(wantError, err, peer.ErrNoAnswer)
	}
}

// The text of an error stays readable when there is no token to hide.
func TestDiscover_NoToken(t *testing.T) {
	t.Parallel()

	var none ocpi230http.CredentialsToken

	client, host := start(t, good())

	_, err := client.Discover(t.Context(), urlOf(t, host+versionsPath), none)
	if !errors.Is(err, peer.ErrNoAnswer) ||
		strings.Contains(err.Error(), "[token]") {
		t.Errorf("the error is %.200v", err)
	}
}

// A redirect could take the token to another address.
func TestDiscover_NoRedirect(t *testing.T) {
	t.Parallel()

	platform := good()
	platform.answer[versionsPath] = redirect
	client, host := start(t, platform)

	_, err := client.Discover(
		t.Context(), urlOf(t, host+versionsPath), theirs(t),
	)
	if !errors.Is(err, peer.ErrNoAnswer) {
		t.Errorf(wantError, err, peer.ErrNoAnswer)
	}

	wantRequests(t, platform, get+versionsPath)
}

// Post and Put send our credentials, and return those of the platform.
func TestPostAndPut(t *testing.T) {
	t.Parallel()

	platform := good()
	client, host := start(t, platform)
	endpoint, token := urlOf(t, host+credentialsPath), theirs(t)
	sent := ours(t)

	posted, err := client.Post(t.Context(), endpoint, token, sent)
	wantTheirs(t, host, posted, err)

	put, err := client.Put(t.Context(), endpoint, token, sent)
	wantTheirs(t, host, put, err)

	wantRequests(t, platform, "POST "+credentialsPath, "PUT "+credentialsPath)

	for _, body := range platform.bodies {
		if got := credentialsOf(t, body); !reflect.DeepEqual(got, sent) {
			t.Errorf("the platform got %v, want %v", got, sent)
		}
	}
}

// wantTheirs checks the credentials of the platform.
func wantTheirs(
	t *testing.T, host string, got ocpi230http.Credentials, err error,
) {
	t.Helper()

	want := credentialsOf(t, strings.ReplaceAll(
		goodCredentials, https+"://"+hostMark, host,
	))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v and the error %v, want %v", got, err, want)
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()

	platform := good()
	platform.data[credentialsPath] = "null"
	client, host := start(t, platform)

	err := client.Delete(
		t.Context(), urlOf(t, host+credentialsPath), theirs(t),
	)
	if err != nil {
		t.Errorf("Delete: %v", err)
	}

	wantRequests(t, platform, "DELETE "+credentialsPath)
}

// A valid answer that reports an error has both status codes.
func TestPost_Refused(t *testing.T) {
	t.Parallel()

	platform := good()
	platform.answer[credentialsPath] = refuse
	client, host := start(t, platform)

	_, err := client.Post(t.Context(), urlOf(t, host+credentialsPath),
		theirs(t), ours(t))

	var refused peer.RefusedError
	if !errors.As(err, &refused) || !errors.Is(err, peer.ErrRefused) {
		t.Fatalf(wantError, err, peer.ErrRefused)
	}

	want := peer.RefusedError{
		Request:    "POST credentials",
		HTTPStatus: http.StatusUnauthorized,
		OcpiStatus: ocpi230http.StatusCodeClientError,
	}
	if refused != want {
		t.Errorf("the error is %+v, want %+v", refused, want)
	}
}

// Without valid credentials in the answer, we don't know if we are registered.
func TestPost_NoValidAnswer(t *testing.T) {
	t.Parallel()

	for name, data := range map[string]string{
		"no credentials": "null",
		"no host":        strings.Replace(goodCredentials, hostMark, "", once),
		"an http URL": strings.Replace(
			goodCredentials, https, plainHTTP, once,
		),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			platform := good()
			platform.data[credentialsPath] = data
			client, host := start(t, platform)

			_, err := client.Post(t.Context(), urlOf(t, host+credentialsPath),
				theirs(t), ours(t))
			if !errors.Is(err, peer.ErrNoAnswer) {
				t.Errorf(wantError, err, peer.ErrNoAnswer)
			}
		})
	}
}

// No error has a token, also when the platform repeats it in its answer. A
// quotation mark is valid in a token, and Go errors can escape it.
func TestErrors_HoldNoToken(t *testing.T) {
	t.Parallel()

	const quoted = `to"ken\of-the-platform`

	token, err := ocpi230http.NewCredentialsToken(quoted)
	if err != nil {
		t.Fatal(err)
	}

	for name, answer := range map[string]http.HandlerFunc{
		"in the headers": func(
			writer http.ResponseWriter, request *http.Request,
		) {
			header := writer.Header()
			header.Set(requestID, ourToken)
			header.Set(correlationID, request.Header.Get("Authorization"))
			header.Set("Content-Type", quoted)

			_, _ = io.WriteString(writer, `{"status_code":"`+ourToken+`"}`)
		},
		"in a broken answer": func(
			writer http.ResponseWriter, _ *http.Request,
		) {
			connection, _, _ := http.NewResponseController(writer).Hijack()
			_, _ = io.WriteString(
				connection, "HTTP/1.1 200 OK\r\n"+quoted+"\r\n\r\n",
			)
			_ = connection.Close()
		},
	} {
		platform := good()
		platform.answer[credentialsPath] = answer
		client, host := start(t, platform)

		_, err := client.Post(
			t.Context(), urlOf(t, host+credentialsPath), token, ours(t),
		)
		if !errors.Is(err, peer.ErrNoAnswer) {
			t.Fatalf("%s: "+wantError, name, err, peer.ErrNoAnswer)
		}

		wantNone(t, err.Error(), ourToken, "of-the-platform",
			base64.StdEncoding.EncodeToString([]byte(quoted)))
	}
}

// wantNone checks that the text has none of the secrets.
func wantNone(t *testing.T, text string, secrets ...string) {
	t.Helper()

	for _, secret := range secrets {
		if strings.Contains(text, secret) {
			t.Errorf("the error has a token: %s", text)
		}
	}
}

// A certificate that we don't trust stops the request.
func TestDiscover_ChecksTheCertificate(t *testing.T) {
	t.Parallel()

	platform := good()
	_, host := start(t, platform)
	client := peer.New(peer.Config{RootCAs: nil, AllowPrivateAddresses: true})

	_, err := client.Discover(
		t.Context(), urlOf(t, host+versionsPath), theirs(t),
	)
	if !errors.Is(err, peer.ErrNoAnswer) {
		t.Errorf(wantError, err, peer.ErrNoAnswer)
	}

	wantRequests(t, platform)
}

// The check is on the address after the DNS lookup, not on the host name.
func TestDial_ChecksTheAddressOfAHostName(t *testing.T) {
	t.Parallel()

	platform := good()
	_, host := start(t, platform)
	client := peer.New(peer.Config{RootCAs: nil, AllowPrivateAddresses: false})

	_, err := client.Discover(t.Context(),
		urlOf(t, strings.Replace(host, "127.0.0.1", "localhost", once)),
		theirs(t))
	if !errors.Is(err, peer.ErrNoAnswer) ||
		!strings.Contains(err.Error(), "private") {
		t.Errorf("Discover: %v, want a refused address", err)
	}
}
