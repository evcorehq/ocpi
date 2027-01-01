//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/testkit/testdb"
)

// Both tokens are valid while a PUT runs, because the other platform can use
// the new one before we read its answer.
func TestRenew_KeepsBothTokens(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	connectionID := registered(
		t, store, tokenA, roleOf(t, netherlands, theParty),
	)

	renew(t, store, connectionID, tokenB)
	wantTokens(t, store, tokenA, tokenB)

	err := store.Renew(t.Context(), connectionID, hashOf(t, tokenC))
	if !errors.Is(err, registry.ErrRenewing) {
		t.Errorf("a second Renew: %v, want %v", err, registry.ErrRenewing)
	}

	err = store.CancelRenewal(t.Context(), connectionID, hashOf(t, tokenB))
	if err != nil {
		t.Errorf("CancelRenewal: %v", err)
	}

	renew(t, store, connectionID, tokenC)
	wantTokens(t, store, tokenA, tokenC)
}

// Of the renewals that start at the same time, one runs. Only its token is
// saved, beside the current one.
func TestRenew_OneRuns(t *testing.T) {
	t.Parallel()

	const writers = 8

	var (
		store        = newStore(t)
		role         = roleOf(t, netherlands, theParty)
		connectionID = registered(t, store, tokenA, role)
		errs         [writers]error
		group        sync.WaitGroup
		started      int
	)

	token := func(writer int) string { return tokenB + strconv.Itoa(writer) }

	for writer := range writers {
		hash := hashOf(t, token(writer))

		group.Go(func() {
			errs[writer] = store.Renew(t.Context(), connectionID, hash)
		})
	}

	group.Wait()

	for writer, err := range errs {
		if isStarted(t, store, token(writer), err) {
			started++
		}
	}

	wantTokens(t, store, tokenA)

	if started != one {
		t.Errorf("%d renewals started, want 1", started)
	}
}

// isStarted reports whether the renewal with the token started. It checks the
// error, and that only a started renewal saved its token.
func isStarted(
	t *testing.T, store *postgres.Store, token string, err error,
) bool {
	t.Helper()

	_, saved := store.ByToken(t.Context(), hashOf(t, token))
	if err == nil && saved == nil {
		return true
	}

	if !errors.Is(err, registry.ErrRenewing) ||
		!errors.Is(saved, registry.ErrUnknown) {
		t.Errorf("Renew: %v, and its token: %v", err, saved)
	}

	return false
}

// A PUT without a valid answer keeps its token until the next success
// (docs/data-model.md). After 2 minutes it no longer stops another PUT.
func TestRenew_AfterALostAnswer(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	store := storeOn(t, database)
	role := roleOf(t, netherlands, theParty)
	connectionID := registered(t, store, tokenA, role)

	renew(t, store, connectionID, tokenB)

	execute(t, database, `
		UPDATE credentials_token
		SET created_at = created_at - interval '2 minutes'`)

	renew(t, store, connectionID, tokenC)
	wantTokens(t, store, tokenA, tokenB, tokenC)

	err := store.Update(t.Context(),
		registrationOf(t, connectionID, tokenC, tokenC, role))
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	for _, old := range []string{tokenA, tokenB} {
		_, err = store.ByToken(t.Context(), hashOf(t, old))
		if !errors.Is(err, registry.ErrUnknown) {
			t.Errorf("ByToken(%s): %v, want %v", old, err, registry.ErrUnknown)
		}
	}

	wantTokens(t, store, tokenC)
}

func renew(t *testing.T, store *postgres.Store, connectionID, token string) {
	t.Helper()

	err := store.Renew(t.Context(), connectionID, hashOf(t, token))
	if err != nil {
		t.Fatalf("Renew: %v", err)
	}
}
