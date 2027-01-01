//go:build !unit && !functional

package coreapi_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/coreapi"
	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

//nolint:gosec // tokens of a test
const (
	gatewayToken = "token-of-the-gateway"
	modulesToken = "token-of-the-modules"
	apiToken     = "token-of-the-csms"

	// The tokens that the platform sends, before and after its registration.
	oldToken = "credentials-token-a"
	newToken = "credentials-token-c"
	// theirToken is the one that the platform gave us.
	theirToken = "credentials-token-b"

	checksPath   = "/v0/token-checks"
	partyPath    = "/v0/parties/NL/TNM"
	endpointPath = partyPath + "/endpoints/locations/SENDER"

	locationsURL = "https://platform.example/locations"

	// twoRoles are the roles of a company that is CPO and eMSP, and one other.
	twoRoles = `{"role":"EMSP","party_id":"tnm","country_code":"nl",` +
		`"business_details":{"name":"A"}},{"role":"CPO","party_id":"TNM",` +
		`"country_code":"NL","business_details":{"name":"A"}},{"role":"CPO",` +
		`"party_id":"BEC","country_code":"BE","business_details":{"name":"B"}}`
)

// must returns value, or stops the test.
func must[T any](tb testing.TB) func(value T, err error) T {
	tb.Helper()

	return func(value T, err error) T {
		tb.Helper()

		if err != nil {
			tb.Fatalf("unexpected error: %v", err)
		}

		return value
	}
}

// api is a running Core API.
type api struct {
	*coreapi.Server

	store *postgres.Store
	log   *strings.Builder
}

func newAPI(tb testing.TB, database *sql.DB) api {
	tb.Helper()

	log := new(strings.Builder)
	store := postgres.New(database, must[tokens.Sealer](tb)(
		tokens.NewSealer([tokens.KeySize]byte{}),
	))

	return api{
		Server: coreapi.New(coreapi.Config{
			Store: store, GatewayToken: gatewayToken,
			ModulesToken: modulesToken, APIToken: apiToken,
			Log: slog.New(slog.NewTextHandler(log, nil)),
		}),
		store: store, log: log,
	}
}

// withPlatform starts a Core API that has one registered platform.
func withPlatform(tb testing.TB) api {
	tb.Helper()

	made := newAPI(tb, testdb.Pool(tb))
	made.register(tb, twoRoles)

	return made
}

// invite adds a pending connection, and returns its ID.
func (a api) invite(tb testing.TB, token string) string {
	tb.Helper()

	return must[registry.Connection](tb)(
		a.store.AddReceiver(tb.Context(), hashOf(tb, token)),
	).ID
}

// register registers a platform with the roles. It changes oldToken for
// newToken.
func (a api) register(tb testing.TB, roles string) {
	tb.Helper()

	type list = ocpi230http.Decoded[ocpi230http.VersionDetails]

	err := a.store.Register(tb.Context(), registry.Registration{
		ConnectionID: a.invite(tb, oldToken),
		Used:         hashOf(tb, oldToken),
		Platform: must[ocpi230http.Decoded[ocpi230http.Credentials]](tb)(
			ocpi230http.Decode[ocpi230http.Credentials](json.RawMessage(
				`{"token":"` + theirToken + `","roles":[` + roles + `],` +
					`"url":"https://platform.example/versions"}`,
			)),
		).Value,
		Version: ocpi230http.VersionNumber230,
		Endpoints: must[list](tb)(
			ocpi230http.Decode[ocpi230http.VersionDetails](json.RawMessage(
				`{"version":"2.3.0","endpoints":[{"identifier":"locations",` +
					`"role":"SENDER","url":"` + locationsURL + `"}]}`,
			)),
		).Value.Endpoints,
		Incoming: hashOf(tb, newToken),
	})
	if err != nil {
		tb.Fatal(err)
	}
}

func hashOf(tb testing.TB, text string) registry.TokenHash {
	tb.Helper()

	return tokens.Hash(must[ocpi230http.CredentialsToken](tb)(
		ocpi230http.NewCredentialsToken(text),
	))
}

// call sends a request with a bearer token, if there is one.
func call(
	handler http.Handler, method, path, token, body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(
		context.Background(), method, path, strings.NewReader(body),
	)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

// check returns the body of a token check.
func check(token string) string { return `{"token":"` + token + `"}` }
