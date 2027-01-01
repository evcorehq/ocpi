//go:build !unit && !functional

package coreapi_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

// contractTest is a request, and the answer that it must get.
type contractTest struct {
	method, path, token, body string
	code                      int
	schema, want              string
}

func contractTests() map[string]contractTest {
	tests := map[string]contractTest{
		"a registered platform": {
			http.MethodPost, checksPath, gatewayToken, check(newToken),
			http.StatusOK, "TokenCheckResult",
			`{"registered":true,"ocpi_version":"2.3.0","parties":[` +
				`{"country_code":"NL","party_id":"TNM",` +
				`"roles":["CPO","EMSP"],"ocpi_version":"2.3.0"},` +
				`{"country_code":"BE","party_id":"BEC",` +
				`"roles":["CPO"],"ocpi_version":"2.3.0"}]}`,
		},
		"a pending platform": {
			http.MethodPost, checksPath, gatewayToken, check(oldToken),
			http.StatusOK, "TokenCheckResult",
			`{"registered":false,"ocpi_version":"2.3.0","parties":[]}`,
		},
		"a party": {
			http.MethodGet, partyPath, modulesToken, "",
			http.StatusOK, "Party",
			`{"country_code":"NL","party_id":"TNM",` +
				`"roles":["CPO","EMSP"],"ocpi_version":"2.3.0"}`,
		},
		"an endpoint": {
			http.MethodGet, endpointPath, gatewayToken, "",
			http.StatusOK, "Endpoint",
			`{"url":"` + locationsURL + `","token":"` + theirToken +
				`","ocpi_version":"2.3.0"}`,
		},
	}
	maps.Copy(tests, map[string]contractTest{
		"no such party": {
			http.MethodGet, "/v0/parties/NL/XXX", gatewayToken, "",
			http.StatusNotFound, problemSchema, "",
		},
		"no such endpoint": {
			http.MethodGet, partyPath + "/endpoints/locations/RECEIVER",
			gatewayToken, "", http.StatusNotFound, problemSchema, "",
		},
		"no such path": {
			http.MethodGet, "/v0/parties/nl/tnm", gatewayToken, "",
			http.StatusNotFound, problemSchema, "",
		},
		"another method": {
			http.MethodGet, checksPath, gatewayToken, "",
			http.StatusMethodNotAllowed, problemSchema, "",
		},
		"no token in the body": {
			http.MethodPost, checksPath, gatewayToken, "{}",
			http.StatusBadRequest, problemSchema, "",
		},
		"a large body": {
			http.MethodPost, checksPath, gatewayToken,
			check(strings.Repeat("a", tooLarge)),
			http.StatusBadRequest, problemSchema, "",
		},
	})

	return tests
}

// Every answer has the schema and the values that the contract gives.
func TestContract(t *testing.T) {
	t.Parallel()

	api := withPlatform(t)
	api.invite(t, oldToken)

	schemas := readContract(t)

	for name, test := range contractTests() {
		got := call(api, test.method, test.path, test.token, test.body)
		if got.Code != test.code {
			t.Errorf("%s: status %d, want %d", name, got.Code, test.code)
		}

		if test.want != "" &&
			strings.TrimSpace(got.Body.String()) != test.want {
			t.Errorf("%s: got %s, want %s", name, got.Body, test.want)
		}

		wantSchema(t, schemas, test.schema, got)
	}
}

const (
	problemSchema = "Problem"
	tooLarge      = 5000
)

// wantSchema checks an answer against a schema of the contract.
func wantSchema(
	t *testing.T, schemas contract, schema string,
	got *httptest.ResponseRecorder,
) {
	t.Helper()

	contentType := "application/json"
	if schema == problemSchema {
		contentType = "application/problem+json"
	}

	if text := got.Header().Get("Content-Type"); text != contentType {
		t.Errorf("%s: type %q, want %q", schema, text, contentType)
	}

	var body any

	err := json.Unmarshal(got.Body.Bytes(), &body)
	if err != nil {
		t.Errorf("%s: %v", schema, err)
	}

	for _, fault := range schemas.faults(schemas[schema], schema, body) {
		t.Error(fault)
	}
}

// Only the gateway gets a token, and the CSMS has an API of its own.
func TestCallers(t *testing.T) {
	t.Parallel()

	const (
		allowed   = http.StatusOK
		forbidden = http.StatusForbidden
		unknown   = http.StatusUnauthorized
	)

	api := withPlatform(t)

	for _, test := range []struct {
		method, path string
		// The status for each caller.
		gateway, modules, csms int
	}{
		{http.MethodPost, checksPath, allowed, forbidden, forbidden},
		{http.MethodGet, partyPath, allowed, allowed, forbidden},
		{http.MethodGet, endpointPath, allowed, forbidden, forbidden},
	} {
		for token, want := range map[string]int{
			gatewayToken: test.gateway, modulesToken: test.modules,
			apiToken: test.csms, "another token": unknown, "": unknown,
		} {
			got := call(api, test.method, test.path, token, check(newToken))
			if got.Code != want {
				t.Errorf("%s with the token %q: status %d, want %d",
					test.path, token, got.Code, want)
			}
		}
	}
}

// A platform can use its token from the moment that we make it, and no longer
// than until it gets the next one.
func TestTokenCheck(t *testing.T) {
	t.Parallel()

	api := newAPI(t, testdb.Pool(t))

	wantCheck := func(step, token string, code int, text string) {
		t.Helper()

		got := call(
			api,
			http.MethodPost,
			checksPath,
			gatewayToken,
			check(token),
		)
		if got.Code != code || !strings.Contains(got.Body.String(), text) {
			t.Errorf("%s: %d %s, want %d with %s",
				step, got.Code, got.Body, code, text)
		}
	}

	wantCheck("before the invitation", oldToken, http.StatusNotFound, "")
	wantCheck("a token that no platform can have", "a b",
		http.StatusNotFound, "")

	api.register(t, twoRoles)
	wantCheck("the old token", oldToken, http.StatusNotFound, "")
	wantCheck("the new token", newToken, http.StatusOK, `"registered":true`)

	api.invite(t, oldToken)
	wantCheck("the pending token", oldToken,
		http.StatusOK, `"registered":false`)
}

// The body is one JSON document. Nothing may follow it but white space.
func TestTokenCheck_OneDocument(t *testing.T) {
	t.Parallel()

	api := withPlatform(t)

	for after, want := range map[string]int{
		"\n": http.StatusOK,
		"{}": http.StatusBadRequest,
		"x":  http.StatusBadRequest,
	} {
		got := call(api, http.MethodPost, checksPath, gatewayToken,
			check(newToken)+after)
		if got.Code != want {
			t.Errorf("with %q after the body: status %d, want %d",
				after, got.Code, want)
		}
	}
}

// The text of a fault of ours goes only to the log.
func TestServer_InternalError(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	api := newAPI(t, database)
	_ = database.Close()

	got := call(api, http.MethodGet, partyPath, modulesToken, "")
	if got.Code != http.StatusInternalServerError ||
		!strings.Contains(got.Body.String(), `"internal error"`) ||
		!strings.Contains(api.log.String(), "closed") {
		t.Errorf("got %d %s and the log %s", got.Code, got.Body, api.log)
	}
}

// BenchmarkTokenCheck measures what the gateway asks for each request. The
// platform is a Hub with many parties, the slowest case.
func BenchmarkTokenCheck(b *testing.B) {
	benchmark(b, http.MethodPost, checksPath, check(newToken))
}

// BenchmarkFindParty measures the search for a party of the same Hub.
func BenchmarkFindParty(b *testing.B) {
	benchmark(b, http.MethodGet, partyPath, "")
}

func benchmark(b *testing.B, method, path, body string) {
	b.Helper()

	const parties = 500

	api := newAPI(b, testdb.Pool(b))
	api.register(b, rolesOf(parties))
	b.ReportAllocs()

	for b.Loop() {
		got := call(api, method, path, gatewayToken, body)
		if got.Code != http.StatusOK {
			b.Fatalf("status %d: %s", got.Code, got.Body)
		}
	}
}

// rolesOf returns the roles of a number of parties. The first one is NL-TNM.
func rolesOf(parties int) string {
	const (
		firstID = 100
		role    = `{"role":"CPO","country_code":"NL",` +
			`"business_details":{"name":"A"},"party_id":"`
	)

	var text strings.Builder

	text.WriteString(role + `TNM"}`)

	for index := range parties {
		text.WriteString("," + role + strconv.Itoa(firstID+index) + `"}`)
	}

	return text.String()
}
