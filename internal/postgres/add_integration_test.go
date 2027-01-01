//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

// As the sender, the core has CREDENTIALS_TOKEN_A and the versions URL before
// its POST. Its own token is valid at once, because the other platform reads
// our versions while the POST runs.
func TestAddSender(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	added := must[registry.Connection](t)(store.AddSender(
		t.Context(), urlOf(t, versionsURL), tokenOf(t, theirToken),
		hashOf(t, tokenB),
	))

	if added.Status != registry.StatusPending ||
		added.VersionsURL != versionsURL {
		t.Errorf("AddSender = %+v", added)
	}

	token := must[ocpi230http.CredentialsToken](t)(
		store.Token(t.Context(), added.ID),
	)
	if !token.Equal(tokenOf(t, theirToken)) {
		t.Error("the token of the platform changed")
	}

	wantTokens(t, store, tokenB)

	err := store.Register(t.Context(), registrationOf(
		t, added.ID, tokenB, tokenB, roleOf(t, netherlands, theParty),
	))
	if err != nil {
		t.Errorf("Register: %v", err)
	}
}

// Without a token of the platform, we can't call it.
func TestToken_Unknown(t *testing.T) {
	t.Parallel()

	store := newStore(t)

	for _, connectionID := range []string{
		pending(t, store, tokenA), unknownID, "1",
	} {
		_, err := store.Token(t.Context(), connectionID)
		if !errors.Is(err, registry.ErrUnknown) {
			t.Errorf("Token(%q): %v, want %v",
				connectionID, err, registry.ErrUnknown)
		}
	}
}

// Both ways to end a connection remove its tokens with it.
func TestUnregisterAndRemove(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	role := roleOf(t, netherlands, theParty)

	err := store.Unregister(
		t.Context(), registered(t, store, tokenA, role), hashOf(t, tokenA),
	)
	if err != nil {
		t.Errorf("Unregister: %v", err)
	}

	err = store.Remove(t.Context(), registered(t, store, tokenB, role))
	if err != nil {
		t.Errorf("Remove: %v", err)
	}

	for _, token := range []string{tokenA, tokenB} {
		_, err = store.ByToken(t.Context(), hashOf(t, token))
		if !errors.Is(err, registry.ErrUnknown) {
			t.Errorf("ByToken: %v, want %v", err, registry.ErrUnknown)
		}
	}
}

func TestGet_Unknown(t *testing.T) {
	t.Parallel()

	store := newStore(t)

	for _, connectionID := range []string{unknownID, "1", ""} {
		_, err := store.Get(t.Context(), connectionID)
		if !errors.Is(err, registry.ErrUnknown) {
			t.Errorf("Get(%q): %v, want %v",
				connectionID, err, registry.ErrUnknown)
		}
	}
}

// A database that is gone gives an error that is not one of the registry.
func TestStore_ReportsTheDatabase(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	store := storeOn(t, database)
	connectionID := pending(t, store, tokenA)

	var start registry.Position

	err := database.Close()
	if err != nil {
		t.Fatal(err)
	}

	_, byToken := store.ByToken(t.Context(), hashOf(t, tokenA))
	_, token := store.Token(t.Context(), connectionID)
	_, list := store.List(t.Context(), start, onePage)
	_, own := store.OwnRoles(t.Context())

	for name, err := range map[string]error{
		"ByToken": byToken, "Token": token, "List": list, "OwnRoles": own,
		"Remove": store.Remove(t.Context(), connectionID),
		"Renew":  store.Renew(t.Context(), connectionID, hashOf(t, tokenB)),
	} {
		if err == nil || errors.Is(err, registry.ErrUnknown) {
			t.Errorf("%s: %v, want the error of the database", name, err)
		}
	}
}
