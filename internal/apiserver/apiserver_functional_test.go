//go:build !unit && !integration

package apiserver_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/apiserver"
	"github.com/evcorehq/ocpiapi/connections"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var errHealth = errors.New("no database")

//nolint:gosec // tokens of a test
const (
	theToken    = "token-of-the-csms"
	otherToken  = "another token"
	rolesPath   = "/v1/roles"
	healthPath  = "/healthz"
	coreAPIPath = "/v0/token-checks"
	refused     = `"code":16`
	bearer      = "Bearer "
	tooLarge    = 1 << 20
)

// roles is a service with one role.
type roles struct {
	connections.UnimplementedConnectionServiceServer
}

func (*roles) GetRoles(
	context.Context, *connections.GetRolesRequest,
) (*connections.GetRolesResponse, error) {
	return &connections.GetRolesResponse{
		Roles: []*connections.CredentialsRole{{
			Role: "CPO", PartyId: "TNM", CountryCode: "NL",
			BusinessDetails: nil,
		}},
	}, nil
}

func (*roles) SetRoles(
	_ context.Context, request *connections.SetRolesRequest,
) (*connections.SetRolesResponse, error) {
	return &connections.SetRolesResponse{Roles: request.GetRoles()}, nil
}

// newServer starts the APIs with HTTP/1 and with HTTP/2 without TLS, as the
// program does. The Core API answers with a teapot.
func newServer(t *testing.T, health error) string {
	t.Helper()

	handler, err := apiserver.New(t.Context(), apiserver.Config{
		Connections: new(roles), Token: theToken,
		Core: http.HandlerFunc(
			func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusTeapot)
			},
		),
		Health: func(context.Context) error { return health },
		Log:    slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewUnstartedServer(handler)
	server.Config.Protocols = apiserver.Protocols()
	server.Start()
	t.Cleanup(server.Close)

	return server.URL
}

// An empty token would open the API to a caller that sends an empty one.
func TestNew_NeedsAToken(t *testing.T) {
	t.Parallel()

	_, err := apiserver.New(t.Context(), apiserver.Config{
		Connections: new(roles), Token: "", Core: http.NotFoundHandler(),
		Health: func(context.Context) error { return nil },
		Log:    slog.New(slog.DiscardHandler),
	})
	if !errors.Is(err, apiserver.ErrNoToken) {
		t.Errorf("New: %v, want %v", err, apiserver.ErrNoToken)
	}
}

func TestREST(t *testing.T) {
	t.Parallel()

	healthy := newServer(t, nil)
	sick := newServer(t, errHealth)

	for name, test := range map[string]struct {
		method, url, token, body string
		code                     int
		text                     string
	}{
		"the service": {
			http.MethodGet, healthy + rolesPath, theToken, "",
			http.StatusOK, `"partyId":"TNM"`,
		},
		"no token": {
			http.MethodGet, healthy + rolesPath, "", "",
			http.StatusUnauthorized, refused,
		},
		"a wrong token": {
			http.MethodGet, healthy + rolesPath, otherToken, "",
			http.StatusUnauthorized, refused,
		},
		"a path of nobody": {
			http.MethodGet, healthy + "/", otherToken, "",
			http.StatusUnauthorized, refused,
		},
		"a large body": {
			http.MethodPut, healthy + rolesPath, theToken,
			`{"roles":[{"partyId":"` + strings.Repeat("a", tooLarge) + `"}]}`,
			http.StatusBadRequest, `"code":3`,
		},
		"the Core API checks the token itself": {
			http.MethodPost, healthy + coreAPIPath, "", "",
			http.StatusTeapot, "",
		},
		"healthy": {
			http.MethodGet, healthy + healthPath, "", "", http.StatusOK, "",
		},
		"not healthy": {
			http.MethodGet, sick + healthPath, "", "",
			http.StatusServiceUnavailable, "",
		},
	} {
		code, text := send(t, test.method, test.url, test.token, test.body)
		if code != test.code || !strings.Contains(text, test.text) {
			t.Errorf("%s: %d %s, want %d with %s",
				name, code, text, test.code, test.text)
		}

		if strings.Contains(text, "no database") {
			t.Errorf("%s: the answer tells the cause: %s", name, text)
		}
	}
}

func TestGRPC(t *testing.T) {
	t.Parallel()

	conn, err := grpc.NewClient(
		strings.TrimPrefix(newServer(t, nil), "http://"),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	client := connections.NewConnectionServiceClient(conn)

	for authorization, want := range map[string]codes.Code{
		bearer + theToken:   codes.OK,
		bearer + otherToken: codes.Unauthenticated,
		"Token " + theToken: codes.Unauthenticated,
	} {
		got, err := client.GetRoles(
			metadata.AppendToOutgoingContext(
				t.Context(), "authorization", authorization,
			),
			new(connections.GetRolesRequest),
		)
		if status.Code(err) != want {
			t.Errorf("%q: %v, want %v", authorization, err, want)
		}

		if want == codes.OK && got.GetRoles() == nil {
			t.Errorf("%q: no roles in %v", authorization, got)
		}
	}
}

// send sends a request, and returns the status code and the body.
func send(
	t *testing.T, method, url, token, body string,
) (int, string) {
	t.Helper()

	request, err := http.NewRequestWithContext(
		t.Context(), method, url, strings.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}

	if token != "" {
		request.Header.Set("Authorization", bearer+token)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}

	text, err := io.ReadAll(response.Body)
	_ = response.Body.Close()

	if err != nil {
		t.Fatal(err)
	}

	return response.StatusCode, strings.ReplaceAll(string(text), " ", "")
}
