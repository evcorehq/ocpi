//go:build !functional && !integration

package registry_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

const (
	netherlands = "NL"
	wanted      = "TNM"
	hubID       = "HUB"

	// early and late are the ages of two connections.
	early = 1
	late  = 2

	none = 0
)

// A direct connection wins over a Hub, then the oldest one wins
// (docs/data-model.md, P4).
func TestBest(t *testing.T) {
	t.Parallel()

	hub := partyOf(t, netherlands, hubID)
	direct := connection("direct", early, nil)
	younger := connection("younger", late, nil)
	behindHub := connection("behind a hub", early, &hub)
	oldHub := connection("old hub", early, &hub)
	lateDirect := connection("late direct", late, nil)
	pending := connection("pending", early, nil)
	pending.Status = registry.StatusPending
	same := connection("a", early, nil)

	tests := map[string]struct {
		party      ocpi230http.Party
		candidates []registry.Connection
		want       []string
	}{
		"none":    {partyOf(t, netherlands, wanted), nil, nil},
		"one":     {partyOf(t, netherlands, wanted), list(direct), ids(direct)},
		"the hub": {hub, list(younger, oldHub), ids(oldHub, younger)},
		"direct before an older hub": {
			partyOf(t, netherlands, wanted),
			list(behindHub, lateDirect), ids(lateDirect),
		},
		"the older direct one": {
			partyOf(t, netherlands, wanted),
			list(younger, direct), ids(direct, younger),
		},
		"never a pending one": {
			partyOf(t, netherlands, wanted),
			list(pending, younger), ids(younger),
		},
		"only a pending one": {
			partyOf(t, netherlands, wanted), list(pending), nil,
		},
		"the same age": {
			partyOf(
				t,
				netherlands,
				wanted,
			), list(direct, same), ids(same, direct),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ids(registry.Best(test.candidates, test.party)...)
			if !slices.Equal(got, test.want) {
				t.Errorf("Best = %q, want %q", got, test.want)
			}
		})
	}
}

// A country code is ISO 3166 alpha-2, and a party ID follows ISO 15118 (OCPI
// 2.3.0 Edition 2, Credentials, CredentialsRole class). The contract with the
// gateway and the modules can hold no other form.
func TestCheckRoles(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		country string
		party   string
		want    error
	}{
		"upper case":      {netherlands, wanted, nil},
		"lower case":      {"nl", "tnm", nil},
		"a digit":         {netherlands, "T1M", nil},
		"a short country": {"N", wanted, registry.ErrRole},
		"a digit country": {"N1", wanted, registry.ErrRole},
		"a short party":   {netherlands, "TN", registry.ErrRole},
		"a hyphen":        {netherlands, "T-M", registry.ErrRole},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := registry.CheckRoles([]ocpi230http.CredentialsRole{
				roleOf(t, test.country, test.party),
			})
			if !errors.Is(err, test.want) {
				t.Errorf("CheckRoles: %v, want %v", err, test.want)
			}
		})
	}
}

// "Every role needs a unique combination of role, party_id and country_code"
// (OCPI 2.3.0 Edition 2, Credentials, Credentials object). Their case does not
// matter.
func TestCheckRoles_RefusesTheSameRoleTwice(t *testing.T) {
	t.Parallel()

	first := roleOf(t, netherlands, wanted)
	other := roleOf(t, netherlands, wanted)
	other.Role = ocpi230types.RoleEMSP

	err := registry.CheckRoles([]ocpi230http.CredentialsRole{first, other})
	if err != nil {
		t.Errorf("CheckRoles of two roles: %v", err)
	}

	err = registry.CheckRoles([]ocpi230http.CredentialsRole{
		first, other, roleOf(t, "nl", "tnm"),
	})
	if !errors.Is(err, registry.ErrRole) {
		t.Errorf("CheckRoles: %v, want %v", err, registry.ErrRole)
	}
}

// The role of the credentials endpoint means nothing, so it is always stored as
// SENDER. Of an interface that is there twice, the first one counts.
func TestEndpoints(t *testing.T) {
	t.Parallel()

	const (
		sender   = ocpi230http.InterfaceRoleSender
		receiver = ocpi230http.InterfaceRoleReceiver
	)

	got := registry.Endpoints([]ocpi230http.Endpoint{
		endpoint(t, ocpi230http.ModuleIDCredentials, receiver, "https://a/1"),
		endpoint(t, ocpi230http.ModuleIDLocations, sender, "https://a/2"),
		endpoint(t, ocpi230http.ModuleIDCredentials, sender, "https://a/3"),
		endpoint(t, ocpi230http.ModuleIDLocations, receiver, "https://a/4"),
		endpoint(t, ocpi230http.ModuleIDLocations, sender, "https://a/5"),
	})

	want := []ocpi230http.Endpoint{
		endpoint(t, ocpi230http.ModuleIDCredentials, sender, "https://a/1"),
		endpoint(t, ocpi230http.ModuleIDLocations, sender, "https://a/2"),
		endpoint(t, ocpi230http.ModuleIDLocations, receiver, "https://a/4"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("Endpoints = %v, want %v", got, want)
	}
}

func list(connections ...registry.Connection) []registry.Connection {
	return connections
}

func ids(connections ...registry.Connection) []string {
	found := make([]string, none, len(connections))
	for _, connection := range connections {
		found = append(found, connection.ID)
	}

	return found
}

// connection returns a registered connection. A larger age is a later one.
func connection(
	name string, age time.Duration, hub *ocpi230http.Party,
) registry.Connection {
	return registry.Connection{
		ID:          name,
		Status:      registry.StatusRegistered,
		VersionsURL: "",
		OcpiVersion: ocpi230http.VersionNumber230,
		Hub:         hub,
		Roles:       nil,
		Endpoints:   nil,
		CreatedAt:   time.Time{}.Add(age),
	}
}

func partyOf(t *testing.T, country, party string) ocpi230http.Party {
	t.Helper()

	countryCode, countryErr := ocpi230types.NewCiString2(country)
	partyID, partyErr := ocpi230types.NewCiString3(party)

	made, err := ocpi230http.NewParty(ocpi230http.PartyFields{
		CountryCode: countryCode, PartyId: partyID,
	})
	if err != nil || countryErr != nil || partyErr != nil {
		t.Fatal(countryErr, partyErr, err)
	}

	return made
}

func roleOf(t *testing.T, country, party string) ocpi230http.CredentialsRole {
	t.Helper()

	name, err := ocpi230types.NewString100("Example")
	if err != nil {
		t.Fatal(err)
	}

	details, err := ocpi230types.NewBusinessDetails(
		ocpi230types.BusinessDetailsFields{
			Name: name, Website: nil, Logo: nil,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	return ocpi230http.CredentialsRole{
		Role:            ocpi230types.RoleCPO,
		BusinessDetails: details,
		Party:           partyOf(t, country, party),
	}
}

func endpoint(
	t *testing.T,
	identifier ocpi230http.ModuleID,
	role ocpi230http.InterfaceRole,
	address string,
) ocpi230http.Endpoint {
	t.Helper()

	url, err := ocpi230types.NewURL(address)
	if err != nil {
		t.Fatal(err)
	}

	return ocpi230http.Endpoint{Identifier: identifier, Role: role, Url: url}
}
