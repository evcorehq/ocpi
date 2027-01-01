//go:build !unit && !functional

package ocpiserver_test

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

const (
	// The requests of the Credentials module.
	get    = "GET " + credentialsPath
	post   = "POST " + credentialsPath
	put    = "PUT " + credentialsPath
	remove = "DELETE " + credentialsPath

	// The answers: the HTTP status, the OCPI status and the header Allow.
	done              = "200 1000 "
	invalid           = "200 2001 "
	badRequest        = "400 2000 "
	unauthorized      = "401 2000 "
	alreadyRegistered = "405 2000 GET, PUT, DELETE"
	notRegistered     = "405 2000 GET, POST"

	// mebibyte is the maximum size of a body.
	mebibyte = 1 << 20

	// once replaces only the first text, and is the size of a list.
	once = 1

	// both is the number of requests that run at the same time.
	both = 2

	// notJSON is a body that cannot be read.
	notJSON = "{"

	// good is the credentials of the other platform. PLATFORM is its address.
	good = `{"token":"` + theirToken + `","url":"PLATFORM/versions",` +
		`"roles":[{"role":"CPO","party_id":"TNM","country_code":"NL",` +
		`"business_details":{"name":"The platform"}}]}`
)

// exchange is a request and its answer.
type exchange struct {
	request string
	token   string
	body    string
	// change changes the request or the core before the request.
	change func(t *testing.T, core core, request *http.Request)
	want   string
}

// Each row is one of the table "Answers" in docs/plans/m2-core.md, which names
// the section of the spec.
func TestCredentials_Answers(t *testing.T) {
	t.Parallel()

	exchanges := unreadable()
	maps.Copy(exchanges, refused())
	maps.Copy(exchanges, failed())
	maps.Copy(exchanges, accepted())

	for name, test := range exchanges {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := test.run(t); got != test.want {
				t.Errorf("the answer is %q, want %q", got, test.want)
			}
		})
	}
}

// run sends the request to a new core.
func (e exchange) run(t *testing.T) string {
	t.Helper()

	core := newCore(t)
	method, path, _ := strings.Cut(e.request, " ")
	request := newRequest(
		t.Context(), method, path, e.token, core.fill(e.body),
	)

	if e.change != nil {
		e.change(t, core, request)
	}

	answer, body := core.send(t, request)

	return fmt.Sprintf("%d %d %s",
		answer.Code, body.StatusCode, answer.Header().Get("Allow"))
}

// unreadable has the requests without a token or with a wrong form.
func unreadable() map[string]exchange {
	return map[string]exchange{
		"no token": {
			get, known, "", without("Authorization"), unauthorized,
		},
		"an unknown token": {get, "unknown", "", nil, unauthorized},
		"an unknown token for another path": {
			"GET /other", "unknown", "", nil, unauthorized,
		},
		"not JSON": {post, waiting, notJSON, nil, badRequest},
		"no body":  {put, known, "", nil, badRequest},
		"above 1 MiB": {
			post, waiting, strings.Repeat(" ", mebibyte) + good, nil,
			"413 2000 ",
		},
		"no request ID": {
			"GET " + versionsPath, known, "", without(requestIDHeader), invalid,
		},
		"no correlation ID": {
			post, waiting, good, without(correlationIDHeader), invalid,
		},
		"no media type": {
			post, waiting, good, without("Content-Type"), invalid,
		},
		"no roles": {
			post, waiting,
			`{"token":"a","url":"https://a.example","roles":[]}`, nil, invalid,
		},
		"an http URL": {
			post, waiting, credentialsJSON("http://a.example"), nil, invalid,
		},
		"a wrong party": {
			put, known, strings.Replace(good, `"NL"`, `"N1"`, once), nil,
			invalid,
		},
	}
}

// refused has the requests that the platform cannot send now.
func refused() map[string]exchange {
	return map[string]exchange{
		"POST of a registered platform": {
			post, known, good, nil, alreadyRegistered,
		},
		"PUT of a pending platform": {put, waiting, good, nil, notRegistered},
		"POST of a registered platform, not JSON": {
			post, known, notJSON, nil, alreadyRegistered,
		},
		"PUT of a pending platform, not JSON": {
			put, waiting, notJSON, nil, notRegistered,
		},
		"DELETE of a pending platform": {
			remove, waiting, "", nil, notRegistered,
		},
		"PATCH": {
			"PATCH " + credentialsPath, known, "{}", nil, alreadyRegistered,
		},
		"PATCH of a pending platform": {
			"PATCH " + credentialsPath, waiting, "{}", nil, notRegistered,
		},
		"POST of the versions": {
			"POST " + versionsPath, known, "", nil, "405 2000 GET",
		},
		"another path": {"GET /ocpi/2.3.0/other", known, "", nil, "404 2000 "},
	}
}

// failed has the requests that fail at the other platform or in the core.
func failed() map[string]exchange {
	return map[string]exchange{
		"the versions cannot be read": {
			post, waiting, credentialsJSON("PLATFORM/gone"), nil, "200 3001 ",
		},
		"no 2.3.0": {
			post, waiting, credentialsJSON("PLATFORM/old"), nil, "200 3002 ",
		},
		"no credentials endpoint": {
			put, known, credentialsJSON("PLATFORM/empty"), nil, "200 3003 ",
		},
		"we have no roles": {get, known, "", removeOwnRoles, "200 3000 "},
		"the token cannot be checked": {
			get, known, "", closeDatabase, "500 3000 ",
		},
	}
}

// accepted has the requests that succeed.
func accepted() map[string]exchange {
	return map[string]exchange{
		"POST":                      {post, waiting, good, nil, "201 1000 "},
		"GET":                       {get, known, "", nil, done},
		"GET of a pending platform": {get, waiting, "", nil, done},
		"PUT":                       {put, known, good, nil, done},
		"DELETE":                    {remove, known, "", nil, done},
	}
}

// fill puts the address of the other platform in the body.
func (c core) fill(body string) string {
	return strings.ReplaceAll(
		body, "PLATFORM", strings.TrimSuffix(c.platform, "/versions"),
	)
}

// without removes a header of the request.
func without(header string) func(*testing.T, core, *http.Request) {
	return func(_ *testing.T, _ core, request *http.Request) {
		request.Header.Del(header)
	}
}

func removeOwnRoles(t *testing.T, core core, _ *http.Request) {
	t.Helper()

	err := core.store.SetOwnRoles(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
}

func closeDatabase(t *testing.T, core core, _ *http.Request) {
	t.Helper()

	err := core.database.Close()
	if err != nil {
		t.Fatal(err)
	}
}

// credentialsOf returns the credentials in the answer.
func credentialsOf(
	t *testing.T, body ocpi230http.Response,
) ocpi230http.Credentials {
	t.Helper()

	return must[ocpi230http.Decoded[ocpi230http.Credentials]](t)(
		ocpi230http.Decode[ocpi230http.Credentials](body.Data),
	).Value
}

// "The credentials object to access the server's platform" has the token that
// the caller uses (OCPI 2.3.0 Edition 2, Credentials, GET method).
func TestGet_ReturnsTheTokenOfTheCaller(t *testing.T) {
	t.Parallel()

	core := newCore(t)

	for _, token := range []string{waiting, known} {
		_, body := core.send(t, newRequest(
			t.Context(), http.MethodGet, credentialsPath, token, "",
		))

		got := credentialsOf(t, body)
		if got.Token.Value() != token ||
			got.Url.Value() != publicURL+versionsPath {
			t.Errorf("GET returned %v, want the token of the request", got)
		}
	}
}

// After a registration only CREDENTIALS_TOKEN_C works, and the platform is
// stored with its token, its roles and its endpoints.
func TestPost_ReplacesTheToken(t *testing.T) {
	t.Parallel()

	core := newCore(t)

	_, body := core.send(t, newRequest(t.Context(), http.MethodPost,
		credentialsPath, waiting, credentialsJSON(core.platform)))
	issued := credentialsOf(t, body).Token

	answer, _ := core.send(t, newRequest(
		t.Context(), http.MethodGet, versionsPath, waiting, "",
	))
	if answer.Code != http.StatusUnauthorized {
		t.Errorf("CREDENTIALS_TOKEN_A gives %d, want 401", answer.Code)
	}

	answer, _ = core.send(t, newRequest(
		t.Context(), http.MethodGet, versionsPath, issued.Value(), "",
	))
	if answer.Code != http.StatusOK {
		t.Errorf("the new token gives %d, want 200", answer.Code)
	}

	connection := must[registry.Connection](t)(
		core.store.ByToken(t.Context(), hashOf(t, issued.Value())),
	)
	token := must[ocpi230http.CredentialsToken](t)(
		core.store.Token(t.Context(), connection.ID),
	)

	if connection.Status != registry.StatusRegistered ||
		len(connection.Roles) != once ||
		len(connection.Endpoints) != once ||
		token.Value() != theirToken {
		t.Errorf("the stored connection is %+v", connection)
	}
}

// Two POSTs with one CREDENTIALS_TOKEN_A: one registers, and the other gets the
// HTTP 405 of a platform that is registered already.
func TestPost_TwoAtOnce(t *testing.T) {
	t.Parallel()

	twoAtOnce(t, http.MethodPost, waiting,
		http.StatusCreated, http.StatusMethodNotAllowed)
}

// Two PUTs with one token: the one that saves last has a token that is gone.
func TestPut_TwoAtOnce(t *testing.T) {
	t.Parallel()

	twoAtOnce(t, http.MethodPut, known,
		http.StatusOK, http.StatusUnauthorized)
}

// twoAtOnce sends two equal requests. Both are past the token check before one
// of them can save. After that, only the token in the answer of the winner
// works.
func twoAtOnce(t *testing.T, method, token string, won, lost int) {
	t.Helper()

	core := newCore(t)

	answers := core.sendTwice(t, method, token)

	winner, loser := <-answers, <-answers
	if winner.Code != won {
		winner, loser = loser, winner
	}

	if winner.Code != won || loser.Code != lost {
		t.Fatalf("the answers are %d and %d, want %d and %d",
			winner.Code, loser.Code, won, lost)
	}

	issued := credentialsOf(t, must[ocpi230http.Response](t)(
		ocpi230http.ParseResponse(winner.Body.Bytes()),
	)).Token.Value()
	for sent, want := range map[string]error{
		issued: nil, token: registry.ErrUnknown,
	} {
		_, err := core.store.ByToken(t.Context(), hashOf(t, sent))
		if !errors.Is(err, want) {
			t.Errorf("ByToken: %v, want %v", err, want)
		}
	}
}

// sendTwice sends the credentials of the platform in two requests at the same
// time.
func (c core) sendTwice(
	t *testing.T, method, token string,
) <-chan *httptest.ResponseRecorder {
	t.Helper()

	address := strings.Replace(c.platform, versionsPath, "/together", once)
	answers := make(chan *httptest.ResponseRecorder, both)

	for range both {
		go func() {
			recorder := httptest.NewRecorder()
			c.handler.ServeHTTP(recorder, newRequest(
				t.Context(), method, credentialsPath, token,
				credentialsJSON(address),
			))

			answers <- recorder
		}()
	}

	return answers
}

// The details list our modules, but not a custom one: it needs an agreement
// with the other platform (OCPI 2.3.0 Edition 2, Versions module, ModuleID).
func TestVersionDetails_LeavesOutCustomModules(t *testing.T) {
	t.Parallel()

	core := newCore(t)

	_, body := core.send(t, newRequest(
		t.Context(), http.MethodGet, detailsPath, known, "",
	))
	details := must[ocpi230http.Decoded[ocpi230http.VersionDetails]](t)(
		ocpi230http.Decode[ocpi230http.VersionDetails](body.Data),
	).Value

	got := make([]string, len(details.Endpoints))
	for index, endpoint := range details.Endpoints {
		got[index] = fmt.Sprintf(
			"%s %s %s",
			endpoint.Identifier,
			endpoint.Role,
			endpoint.Url.Value(),
		)
	}

	want := []string{
		"credentials SENDER " + publicURL + credentialsPath,
		"locations SENDER " + publicURL + "/ocpi/2.3.0/locations/sender",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the endpoints are %q, want %q", got, want)
	}
}

func TestVersions(t *testing.T) {
	t.Parallel()

	_, body := newCore(t).send(t, newRequest(
		t.Context(), http.MethodGet, versionsPath, waiting, "",
	))

	want := `[{"version":"2.3.0","url":"` + publicURL + detailsPath + `"}]`
	if string(body.Data) != want {
		t.Errorf("the versions are %s, want %s", body.Data, want)
	}
}
