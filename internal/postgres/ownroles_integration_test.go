//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

// SetOwnRoles replaces all our roles, and keeps their order.
func TestSetOwnRoles(t *testing.T) {
	t.Parallel()

	store := newStore(t)

	for _, want := range [][]ocpi230http.CredentialsRole{
		{fullRole(t, netherlands, theParty), roleOf(t, belgium, belgianID)},
		{roleOf(t, belgium, belgianID)},
		nil,
	} {
		err := store.SetOwnRoles(t.Context(), want)
		if err != nil {
			t.Fatalf("SetOwnRoles: %v", err)
		}

		got := must[[]ocpi230http.CredentialsRole](t)(
			store.OwnRoles(t.Context()),
		)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("OwnRoles = %v, want %v", got, want)
		}
	}
}

// A stored value that the OCPI types refuse gives an error, not an empty field.
func TestOwnRoles_RefusesACorruptRow(t *testing.T) {
	t.Parallel()

	for _, column := range []string{
		"party_id", "country_code", "name", "website", "logo_url",
		"logo_thumbnail", "logo_type",
	} {
		t.Run(column, func(t *testing.T) {
			t.Parallel()

			refusesCorrupt(t, column)
		})
	}
}

func refusesCorrupt(t *testing.T, column string) {
	t.Helper()

	database := testdb.Pool(t)
	store := storeOn(t, database)

	err := store.SetOwnRoles(
		t.Context(), []ocpi230http.CredentialsRole{
			fullRole(t, netherlands, theParty),
		},
	)
	if err != nil {
		t.Fatalf("SetOwnRoles: %v", err)
	}

	// No OCPI type accepts a control character.
	execute(t, database, "UPDATE own_role SET "+column+" = E'\\x07'")

	_, err = store.OwnRoles(t.Context())
	if err == nil {
		t.Error("OwnRoles returned no error")
	}
}

// Without the database there are no roles, and no change.
func TestOwnRoles_NeedTheDatabase(t *testing.T) {
	t.Parallel()

	database := testdb.Pool(t)
	store := storeOn(t, database)

	err := database.Close()
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.OwnRoles(t.Context())
	if err == nil {
		t.Error("OwnRoles returned no error")
	}

	err = store.SetOwnRoles(t.Context(), nil)
	if err == nil {
		t.Error("SetOwnRoles returned no error")
	}
}

// A party with a wrong form is refused before it is stored.
func TestSetOwnRoles_Refuses(t *testing.T) {
	t.Parallel()

	err := newStore(t).SetOwnRoles(
		t.Context(), []ocpi230http.CredentialsRole{roleOf(t, "N1", theParty)},
	)
	if !errors.Is(err, registry.ErrRole) {
		t.Errorf("SetOwnRoles: %v, want %v", err, registry.ErrRole)
	}
}
