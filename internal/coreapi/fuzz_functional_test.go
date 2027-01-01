//go:build !unit && !integration

package coreapi_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/coreapi"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

// empty is a store that knows nobody.
type empty struct{}

func (empty) ByToken(
	context.Context, registry.TokenHash,
) (registry.Connection, error) {
	var none registry.Connection

	return none, registry.ErrUnknown
}

func (empty) FindParty(
	context.Context, ocpi230http.Party,
) (registry.Connection, error) {
	var none registry.Connection

	return none, registry.ErrUnknown
}

func (empty) FindEndpoint(
	context.Context, ocpi230http.Party,
	ocpi230http.ModuleID, ocpi230http.InterfaceRole,
) (registry.Route, error) {
	var none registry.Route

	return none, registry.ErrUnknown
}

func (empty) Token(
	context.Context, string,
) (ocpi230http.CredentialsToken, error) {
	var none ocpi230http.CredentialsToken

	return none, registry.ErrUnknown
}

// No path and no body of the gateway causes a panic or an HTTP 5xx, and each
// answer is a JSON object.
func FuzzServer(f *testing.F) {
	f.Add(http.MethodPost, "/v0/token-checks", `{"token":"a"}`)
	f.Add(http.MethodPost, "/v0/token-checks", `{"token":`)
	f.Add(http.MethodGet, "/v0/parties/NL/TNM", "")
	f.Add(http.MethodGet, "/v0/parties/NL/TNM/endpoints/locations/SENDER", "")
	f.Add(http.MethodGet, "//v0/parties/NL/TNM/", "null")

	const token = "token-of-the-gateway"

	server := coreapi.New(coreapi.Config{
		Store: empty{}, GatewayToken: token, ModulesToken: "", APIToken: "",
		Log: slog.New(slog.DiscardHandler),
	})

	f.Fuzz(func(t *testing.T, method, path, body string) {
		request := httptest.NewRequestWithContext(
			t.Context(), http.MethodGet, "/", strings.NewReader(body),
		)
		request.Method, request.URL.Path = method, path
		request.Header.Set("Authorization", "Bearer "+token)

		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, request)

		var answer map[string]any

		err := json.Unmarshal(recorder.Body.Bytes(), &answer)
		if err != nil || recorder.Code >= http.StatusInternalServerError ||
			recorder.Code == http.StatusOK {
			t.Errorf("%s %q: %d %s", method, path, recorder.Code, recorder.Body)
		}
	})
}
