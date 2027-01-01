//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/testkit/testdb"
)

// onePage is a page size above the number of connections in a test.
const onePage = 100

const locations = "locations"

// Country codes and party IDs are case-insensitive in OCPI 2.3.0.
func TestFindParty_IgnoresCase(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	connectionID := registered(t, store, tokenA,
		roleOf(t, "nl", "tnm"), roleOf(t, "be", "bec"))

	got := must[registry.Connection](t)(
		store.FindParty(t.Context(), partyOf(t, "Nl", "tNm")),
	)
	if got.ID != connectionID || len(got.Roles) != one {
		t.Fatalf("FindParty = %+v, want %s with one role", got, connectionID)
	}

	party := got.Roles[len(got.Roles)-one].Party
	if party.CountryCode().Value() != netherlands ||
		party.PartyId().Value() != theParty {
		t.Errorf("the stored party is %s", party)
	}
}

// A direct connection wins over an older Hub.
func TestFindParty_PrefersADirectConnection(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	role := roleOf(t, netherlands, theParty)
	hub := partyOf(t, netherlands, hubID)
	behindHub := registrationOf(
		t, pending(t, store, tokenA), tokenA, tokenA, role,
	)
	behindHub.Platform.HubParty = &hub

	err := store.Register(t.Context(), behindHub)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	direct := registered(t, store, tokenB, role)

	got := must[registry.Connection](t)(
		store.FindParty(t.Context(), partyOf(t, netherlands, theParty)),
	)
	if got.ID != direct {
		t.Errorf("FindParty = %s, want %s", got.ID, direct)
	}

	_, err = store.FindParty(t.Context(), hub)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("FindParty of no role: %v, want %v", err, registry.ErrUnknown)
	}
}

// A page of 50 connections costs as many statements as a page of 1.
func TestListConnections_Statements(t *testing.T) {
	t.Parallel()

	const (
		small = one
		large = 50
	)

	var start registry.Position

	database, counter := testdb.Traced(t)
	store := storeOn(t, database)

	for index := range large {
		registered(t, store, fmt.Sprint("token-", index),
			roleOf(t, netherlands, theParty))
	}

	count := func(size int32) int64 {
		counter.Reset()

		page := must[[]registry.Connection](t)(
			store.List(t.Context(), start, size),
		)
		if len(page) != int(size) || len(page[size-one].Roles) != one {
			t.Fatalf("List(%d) returned %d connections", size, len(page))
		}

		return counter.Count()
	}

	if few, many := count(small), count(large); few != many {
		t.Errorf("%d statements for %d connections, %d for %d",
			few, small, many, large)
	}
}

// The list has the oldest connection first, and each page starts after the
// last one of the page before.
func TestList_Pages(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	want := []string{
		pending(t, store, tokenA),
		registered(t, store, tokenB, roleOf(t, netherlands, theParty)),
		pending(t, store, tokenC),
	}

	var after registry.Position

	got := make([]string, none, len(want))

	for range want {
		page := must[[]registry.Connection](t)(
			store.List(t.Context(), after, one),
		)
		for _, connection := range page {
			got = append(got, connection.ID)
			after = registry.Position{
				CreatedAt: connection.CreatedAt, ID: connection.ID,
			}
		}
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("the pages have %v, want %v", got, want)
	}

	last := must[[]registry.Connection](t)(
		store.List(t.Context(), after, onePage),
	)
	if len(last) > none {
		t.Errorf("the page after the last one has %v", last)
	}

	_, err := store.List(
		t.Context(),
		registry.Position{CreatedAt: after.CreatedAt, ID: "1"},
		one,
	)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("List after no UUID: %v, want %v", err, registry.ErrUnknown)
	}
}

// One company can have a connection for each of its roles, so the oldest one
// that has the endpoint gives it (docs/data-model.md, P4).
func TestFindEndpoint(t *testing.T) {
	t.Parallel()

	store := newStore(t)
	role := roleOf(t, netherlands, theParty)
	party := partyOf(t, netherlands, theParty)
	hub := partyOf(t, netherlands, hubID)

	behindHub := registrationOf(
		t, pending(t, store, tokenA), tokenA, tokenA, role,
	)
	behindHub.Platform.HubParty = &hub
	behindHub.Endpoints = endpointsOf(t, "tariffs")
	first := registrationOf(t, pending(t, store, tokenB), tokenB, tokenB, role)
	first.Endpoints = endpointsOf(t, locations)
	second := registrationOf(t, pending(t, store, tokenC), tokenC, tokenC, role)
	second.Endpoints = endpointsOf(t, locations, "tokens")

	for _, registration := range []registry.Registration{
		behindHub, first, second,
	} {
		err := store.Register(t.Context(), registration)
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
	}

	for identifier, want := range map[ocpi230http.ModuleID]string{
		locations: first.ConnectionID, "tokens": second.ConnectionID,
	} {
		got, err := store.FindEndpoint(
			t.Context(), party, identifier, ocpi230http.InterfaceRoleSender,
		)
		if err != nil || got.ConnectionID != want {
			t.Errorf("%s: got %+v, %v, want %q", identifier, got, err, want)
		}
	}

	// Only the Hub has it, and a direct connection wins over a Hub.
	_, err := store.FindEndpoint(
		t.Context(), party, "tariffs", ocpi230http.InterfaceRoleSender,
	)
	if !errors.Is(err, registry.ErrUnknown) {
		t.Errorf("tariffs: %v, want %v", err, registry.ErrUnknown)
	}
}

// endpointsOf returns a SENDER endpoint for each module.
func endpointsOf(
	t *testing.T, identifiers ...ocpi230http.ModuleID,
) []ocpi230http.Endpoint {
	t.Helper()

	endpoints := make([]ocpi230http.Endpoint, none, len(identifiers))

	for _, identifier := range identifiers {
		endpoints = append(endpoints, ocpi230http.Endpoint{
			Identifier: identifier,
			Role:       ocpi230http.InterfaceRoleSender,
			Url:        urlOf(t, versionsURL+string(identifier)),
		})
	}

	return endpoints
}
