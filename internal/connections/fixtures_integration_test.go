//go:build !unit && !functional

package connections_test

import (
	"crypto/rand"
	"database/sql"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/connections"
	"github.com/evcorehq/ocpi/internal/handshake"
	"github.com/evcorehq/ocpi/internal/ocpiserver"
	"github.com/evcorehq/ocpi/internal/peer"
	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230types"
	api "github.com/evcorehq/ocpiapi/connections"
	"github.com/evcorehq/testkit/testdb"
)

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

// core is a running core with its service.
type core struct {
	*connections.Service

	store    *postgres.Store
	database *sql.DB
	log      *strings.Builder
}

// newCore starts a core on a database of its own. It has no roles.
func newCore(t *testing.T) core {
	t.Helper()

	server := httptest.NewUnstartedServer(nil)
	publicURL := "https://" + server.Listener.Addr().String()
	versionsURL := must[ocpi230types.URL](t)(ocpiserver.VersionsURL(publicURL))
	database := testdb.Pool(t)
	store := postgres.New(database, must[tokens.Sealer](t)(
		tokens.NewSealer([tokens.KeySize]byte{}),
	))

	// The certificate is the same for every server of httptest.
	server.StartTLS()
	t.Cleanup(server.Close)

	transport, isTransport := server.Client().Transport.(*http.Transport)
	if !isTransport {
		t.Fatal("the test server has no *http.Transport")
	}

	client := peer.New(peer.Config{
		RootCAs:               transport.TLSClientConfig.RootCAs,
		AllowPrivateAddresses: true,
	})
	server.Config.Handler = must[*ocpiserver.Server](t)(
		ocpiserver.New(ocpiserver.Config{
			Credentials: handshake.NewReceiver(
				store, client, versionsURL, rand.Reader,
			),
			PublicURL: publicURL, Modules: nil,
			Log: slog.New(slog.DiscardHandler), Now: time.Now,
		}),
	)

	log := new(strings.Builder)

	return core{
		Service: connections.New(
			store,
			handshake.NewSender(store, client, versionsURL, rand.Reader),
			slog.New(slog.NewTextHandler(log, nil)),
		),
		store: store, database: database, log: log,
	}
}

// withRole starts a core that is the CPO NL-partyID.
func withRole(t *testing.T, partyID string) core {
	t.Helper()

	made := newCore(t)

	must[*api.SetRolesResponse](t)(made.SetRoles(
		t.Context(), &api.SetRolesRequest{
			Roles: []*api.CredentialsRole{roleOf(partyID)},
		},
	))

	return made
}

// roleOf returns a role of the party with every field.
func roleOf(partyID string) *api.CredentialsRole {
	role := full()
	role.PartyId = partyID

	return role
}

// invite makes a connection for another platform.
func (c core) invite(t *testing.T) *api.CreateConnectionResponse {
	t.Helper()

	return must[*api.CreateConnectionResponse](t)(c.CreateConnection(
		t.Context(), new(api.CreateConnectionRequest),
	))
}

// join registers the core with the other one.
func (c core) join(t *testing.T, other core) *api.Connection {
	t.Helper()

	invitation := other.invite(t)

	return must[*api.RegisterResponse](t)(c.Register(
		t.Context(), &api.RegisterRequest{
			VersionsUrl: invitation.GetVersionsUrl(),
			Token:       invitation.GetToken(),
		},
	)).GetConnection()
}

// forget removes every connection, so that the core refuses their tokens.
func (c core) forget(t *testing.T) {
	t.Helper()

	_, err := c.database.ExecContext(t.Context(), "DELETE FROM connection")
	if err != nil {
		t.Fatal(err)
	}
}

// wantCause checks that the log has the error of a closed database.
func (c core) wantCause(t *testing.T) {
	t.Helper()

	if !strings.Contains(c.log.String(), cause) {
		t.Errorf("the log has no cause: %s", c.log)
	}
}

// spoilTokens replaces the saved tokens, as if the key had changed.
func (c core) spoilTokens(t *testing.T) {
	t.Helper()

	_, err := c.database.ExecContext(
		t.Context(), "UPDATE credentials_token SET sealed = '\\x00' "+
			"WHERE direction = 'OUTGOING'",
	)
	if err != nil {
		t.Fatal(err)
	}
}
