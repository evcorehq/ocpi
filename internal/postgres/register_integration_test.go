//go:build !unit && !functional

package postgres_test

import (
	"database/sql"
	"errors"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

// Of several POSTs with one CREDENTIALS_TOKEN_A, one registers the platform.
// The others get the error that becomes HTTP 405 (OCPI 2.3.0 Edition 2,
// Credentials, POST method).
func TestRegister_OneWinner(t *testing.T) {
	t.Parallel()

	const writers = 8

	var (
		database     = testdb.Pool(t)
		store        = storeOn(t, database)
		connectionID = pending(t, store, tokenA)
		results      = make(chan error, writers)
		group        sync.WaitGroup
	)

	for writer := range writers {
		registration := registrationOf(t, connectionID, tokenA,
			tokenB+strconv.Itoa(writer), roleOf(t, netherlands, theParty))

		group.Go(func() {
			results <- store.Register(t.Context(), registration)
		})
	}

	group.Wait()
	close(results)

	if won := winners(t, results, registry.ErrRegistered); won != one {
		t.Errorf("%d registrations succeeded, want 1", won)
	}

	for _, direction := range []string{"INCOMING", "OUTGOING"} {
		if got := currentTokens(t, database, direction); got != one {
			t.Errorf("%d current %s tokens, want 1", got, direction)
		}
	}
}

// winners counts the writers that succeeded, and checks the error of those that
// lost.
func winners(t *testing.T, results <-chan error, lost error) int {
	t.Helper()

	var won int

	for err := range results {
		if err == nil {
			won++
		} else if !errors.Is(err, lost) {
			t.Errorf("a writer that lost: %v, want %v", err, lost)
		}
	}

	return won
}

// currentTokens counts the current tokens of one direction.
func currentTokens(t *testing.T, database *sql.DB, direction string) int {
	t.Helper()

	var count int

	err := database.QueryRowContext(t.Context(), `
		SELECT count(*) FROM credentials_token
		WHERE direction = $1 AND state = 'CURRENT'`, direction,
	).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	return count
}

// A registration comes back with every field, in the order of the platform.
func TestRegister_KeepsEveryField(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	connectionID := pending(t, store, tokenA)
	hub := partyOf(t, netherlands, hubID)
	registration := registrationOf(t, connectionID, tokenA, tokenB,
		fullRole(t, belgium, belgianID), roleOf(t, netherlands, theParty))
	registration.Platform.HubParty = &hub

	err := store.Register(t.Context(), registration)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	got := must[registry.Connection](t)(store.Get(t.Context(), connectionID))

	want := registry.Connection{
		ID:          connectionID,
		Status:      registry.StatusRegistered,
		VersionsURL: versionsURL,
		OcpiVersion: ocpi230http.VersionNumber230,
		Hub:         &hub,
		Roles:       registration.Platform.Roles,
		Endpoints:   registration.Endpoints,
		CreatedAt:   got.CreatedAt,
	}
	if !reflect.DeepEqual(got, want) || got.CreatedAt.IsZero() {
		t.Errorf("Get = %+v, want %+v", got, want)
	}

	token := must[ocpi230http.CredentialsToken](t)(
		store.Token(t.Context(), connectionID),
	)
	if !token.Equal(tokenOf(t, theirToken)) {
		t.Error("the token of the platform changed")
	}
}

// A platform that registers does not change another connection, even when both
// have the same party.
func TestRegister_KeepsOtherConnections(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	role := roleOf(t, netherlands, theParty)
	first := registered(t, store, tokenA, role)
	before := must[registry.Connection](t)(store.Get(t.Context(), first))

	registered(t, store, tokenB, role)

	after := must[registry.Connection](t)(store.ByToken(
		t.Context(), hashOf(t, tokenA),
	))
	if !reflect.DeepEqual(before, after) {
		t.Errorf("the connection is %+v, want %+v", after, before)
	}
}

// A successful PUT replaces the tokens, the roles and the endpoints at once.
func TestUpdate_ReplacesEverything(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	connectionID := registered(
		t, store, tokenA, roleOf(t, netherlands, theParty),
	)
	update := registrationOf(
		t, connectionID, tokenA, tokenB, roleOf(t, belgium, belgianID),
	)
	update.Endpoints = update.Endpoints[:one]

	err := store.Update(t.Context(), update)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	_, err = store.ByToken(t.Context(), hashOf(t, tokenA))
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("ByToken of the old token: %v, want %v",
			err, registry.ErrUnknown)
	}

	got := must[registry.Connection](t)(
		store.ByToken(t.Context(), hashOf(t, tokenB)),
	)
	if !reflect.DeepEqual(got.Roles, update.Platform.Roles) ||
		!reflect.DeepEqual(got.Endpoints, update.Endpoints) {
		t.Errorf("roles %v and endpoints %v, want %v and %v",
			got.Roles, got.Endpoints, update.Platform.Roles, update.Endpoints)
	}
}

// A change that fails in the middle changes nothing.
func TestUpdate_RollsBack(t *testing.T) {
	t.Parallel()

	for _, table := range []string{
		"connection_role", "connection_endpoint", "credentials_token",
	} {
		t.Run(table, func(t *testing.T) {
			t.Parallel()

			rollsBack(t, table)
		})
	}
}

// rollsBack makes the table refuse rows during an update.
func rollsBack(t *testing.T, table string) {
	t.Helper()

	database := testdb.Pool(t)
	store := storeOn(t, database)
	connectionID := registered(
		t, store, tokenA, roleOf(t, netherlands, theParty),
	)
	before := must[registry.Connection](t)(
		store.Get(t.Context(), connectionID),
	)

	execute(t, database, `
		CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql
		AS $$ BEGIN RAISE 'refused'; END $$;
		CREATE TRIGGER refuse BEFORE INSERT ON `+table+`
		FOR EACH ROW EXECUTE FUNCTION refuse()`)

	err := store.Update(t.Context(), registrationOf(
		t, connectionID, tokenA, tokenB, roleOf(t, belgium, belgianID),
	))
	if err == nil {
		t.Error("Update returned no error")
	}

	after := must[registry.Connection](t)(
		store.ByToken(t.Context(), hashOf(t, tokenA)),
	)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("the connection is %+v, want %+v", after, before)
	}
}

// Each change needs the right status and a token that still exists.
func TestChanges_Refuse(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	role := roleOf(t, netherlands, theParty)
	waiting := pending(t, store, tokenA)
	complete := registered(t, store, tokenB, role)

	tests := map[string]struct {
		err  error
		want error
	}{
		"register with another token": {
			store.Register(t.Context(),
				registrationOf(t, waiting, tokenC, tokenC, role)),
			registry.ErrUnknown,
		},
		"register an unknown connection": {
			store.Register(t.Context(),
				registrationOf(t, unknownID, tokenA, tokenC, role)),
			registry.ErrUnknown,
		},
		"update before the registration": {
			store.Update(t.Context(),
				registrationOf(t, waiting, tokenA, tokenC, role)),
			registry.ErrNotRegistered,
		},
		"update with another token": {
			store.Update(t.Context(),
				registrationOf(t, complete, tokenA, tokenC, role)),
			registry.ErrUnknown,
		},
		"renew before the registration": {
			store.Renew(t.Context(), waiting, hashOf(t, tokenC)),
			registry.ErrNotRegistered,
		},
		"unregister before the registration": {
			store.Unregister(t.Context(), waiting, hashOf(t, tokenA)),
			registry.ErrNotRegistered,
		},
		"unregister with another token": {
			store.Unregister(t.Context(), complete, hashOf(t, tokenA)),
			registry.ErrUnknown,
		},
		"remove an unknown connection": {
			store.Remove(t.Context(), unknownID), registry.ErrUnknown,
		},
		"remove an ID that is no UUID": {
			store.Remove(t.Context(), "no-uuid"), registry.ErrUnknown,
		},
	}

	for name, test := range tests {
		if !errors.Is(test.err, test.want) {
			t.Errorf("%s: %v, want %v", name, test.err, test.want)
		}
	}
}
