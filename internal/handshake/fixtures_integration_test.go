//go:build !unit && !functional

package handshake_test

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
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
	"github.com/evcorehq/testkit/testdb"
)

const (
	theParty   = "TNM"
	otherParty = "SND"
	unknownID  = "00000000-0000-4000-8000-000000000000"

	// The token that our operator gave the other platform, and the one of the
	// other platform for us.
	tokenA = "credentials-token-a"
	tokenC = "credentials-token-c"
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

// core is one instance of the core.
type core struct {
	sender      handshake.Sender
	receiver    handshake.Receiver
	store       *postgres.Store
	versionsURL ocpi230types.URL
}

// newCore starts a core on a database of its own, with one CPO role.
func newCore(t *testing.T, partyID string) core {
	t.Helper()

	made := instanceOn(t, testdb.Pool(t))

	err := made.store.SetOwnRoles(
		t.Context(), credentialsOf(t, partyID).Roles,
	)
	if err != nil {
		t.Fatal(err)
	}

	return made
}

// instanceOn starts an instance of the core on the database.
func instanceOn(t *testing.T, database *sql.DB) core {
	t.Helper()

	server := httptest.NewUnstartedServer(nil)
	publicURL := "https://" + server.Listener.Addr().String()
	versionsURL := must[ocpi230types.URL](t)(ocpiserver.VersionsURL(publicURL))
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
	receiver := handshake.NewReceiver(
		store, client, versionsURL, rand.Reader,
	)
	server.Config.Handler = must[*ocpiserver.Server](t)(
		ocpiserver.New(ocpiserver.Config{
			Credentials: receiver,
			PublicURL:   publicURL, Modules: nil,
			Log: slog.New(slog.DiscardHandler), Now: time.Now,
		}),
	)

	return core{
		sender: handshake.NewSender(
			store, client, versionsURL, rand.Reader,
		),
		receiver:    receiver,
		store:       store,
		versionsURL: versionsURL,
	}
}

// credentialsOf returns credentials with one CPO role.
func credentialsOf(
	t *testing.T, partyID string,
) ocpi230http.Credentials {
	t.Helper()

	return must[ocpi230http.Decoded[ocpi230http.Credentials]](t)(
		ocpi230http.Decode[ocpi230http.Credentials](json.RawMessage(
			`{"token":"` + tokenC + `",` +
				`"url":"https://platform.example/versions",` +
				`"roles":[{"role":"CPO","party_id":"` + partyID + `",` +
				`"country_code":"NL","business_details":{"name":"A"}}]}`,
		)),
	).Value
}

func tokenOf(t *testing.T, text string) ocpi230http.CredentialsToken {
	t.Helper()

	return must[ocpi230http.CredentialsToken](t)(
		ocpi230http.NewCredentialsToken(text),
	)
}

func hashOf(t *testing.T, text string) registry.TokenHash {
	t.Helper()

	return tokens.Hash(tokenOf(t, text))
}

// pending returns a caller that our operator invited.
func (c core) pending(t *testing.T) handshake.Caller {
	t.Helper()

	must[registry.Connection](t)(
		c.store.AddReceiver(t.Context(), hashOf(t, tokenA)),
	)

	return caller(t, c, tokenOf(t, tokenA))
}

// credentials returns the credentials that the platform sends to another one,
// which then may call it.
func (c core) credentials(t *testing.T) ocpi230http.Credentials {
	t.Helper()

	sent := credentialsOf(t, otherParty)
	sent.Url = c.versionsURL

	must[registry.Connection](t)(
		c.store.AddReceiver(t.Context(), hashOf(t, tokenC)),
	)

	return sent
}

// caller authenticates the token.
func caller(
	t *testing.T, core core, token ocpi230http.CredentialsToken,
) handshake.Caller {
	t.Helper()

	return must[handshake.Caller](t)(
		core.receiver.Authenticate(t.Context(), token),
	)
}
