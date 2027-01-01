//go:build !functional && !integration

package connections_test

import (
	"math"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/connections"
	"github.com/evcorehq/ocpi230http"
	api "github.com/evcorehq/ocpiapi/connections"
	"google.golang.org/protobuf/proto"
)

// The error names the field that the operator must correct.
func TestParseRoles_Wrong(t *testing.T) {
	t.Parallel()

	for field, change := range wrongRoles() {
		wrong := full()
		change(wrong)

		_, err := connections.ParseRoles(
			[]*api.CredentialsRole{short(), wrong},
		)
		if err == nil || !strings.Contains(err.Error(), field) {
			t.Errorf("got the error %v, want one of %s", err, field)
		}
	}
}

// wrongRoles has a change for each field. The key is the name in the error.
func wrongRoles() map[string]func(role *api.CredentialsRole) {
	return map[string]func(role *api.CredentialsRole){
		"roles[1].role": func(role *api.CredentialsRole) {
			role.Role = "BOSS"
		},
		"roles[1].party_id": func(role *api.CredentialsRole) {
			role.PartyId = "LONG"
		},
		"roles[1].country_code": func(role *api.CredentialsRole) {
			role.CountryCode = ""
		},
		"roles[1]: ": func(role *api.CredentialsRole) {
			role.PartyId = "TN"
		},
		"roles[1].business_details: required": func(
			role *api.CredentialsRole,
		) {
			role.BusinessDetails = nil
		},
		"roles[1].business_details.name": func(role *api.CredentialsRole) {
			role.BusinessDetails.Name = ""
		},
		"roles[1].business_details.website": func(role *api.CredentialsRole) {
			role.BusinessDetails.Website = "no URL"
		},
		"roles[1].business_details.logo.url": func(role *api.CredentialsRole) {
			role.BusinessDetails.Logo.Url = ""
		},
		"roles[1].business_details.logo.category": func(
			role *api.CredentialsRole,
		) {
			role.BusinessDetails.Logo.Category = ""
		},
		"roles[1].business_details.logo.type": func(
			role *api.CredentialsRole,
		) {
			role.BusinessDetails.Logo.Type = "image/png"
		},
		"roles[1].business_details.logo.width": func(
			role *api.CredentialsRole,
		) {
			role.BusinessDetails.Logo.Width = new(int32(math.MaxInt32))
		},
		"roles[1].business_details.logo.height": func(
			role *api.CredentialsRole,
		) {
			role.BusinessDetails.Logo.Height = new(int32(-maxPixels))
		},
	}
}

// A party can have each role once.
func TestParseRoles_Twice(t *testing.T) {
	t.Parallel()

	_, err := connections.ParseRoles([]*api.CredentialsRole{full(), full()})
	if err == nil {
		t.Error("the same role twice gives no error")
	}
}

// Roles from outside never stop the program, and roles that are accepted keep
// the sent values.
func FuzzParseRoles(f *testing.F) {
	for _, roles := range seedRoles() {
		// A text that is not UTF-8 is the only possible error.
		seed, _ := proto.Marshal(&api.SetRolesRequest{Roles: roles})
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		request := new(api.SetRolesRequest)
		if proto.Unmarshal(data, request) != nil {
			return
		}

		roles, err := connections.ParseRoles(request.GetRoles())
		if err == nil {
			wantSent(t, roles, request.GetRoles())

			return
		}

		wantInvalid(t, err)

		if roles != nil {
			t.Errorf("got %v with an error", roles)
		}
	})
}

// wantSent compares the fields that every role has.
func wantSent(
	t *testing.T,
	roles []ocpi230http.CredentialsRole,
	sent []*api.CredentialsRole,
) {
	t.Helper()

	if len(roles) != len(sent) {
		t.Fatalf("got %d roles, want %d", len(roles), len(sent))
	}

	for index, role := range roles {
		want := sent[index]
		if string(role.Role) != want.GetRole() ||
			role.Party.PartyId().Value() != want.GetPartyId() ||
			role.Party.CountryCode().Value() != want.GetCountryCode() ||
			role.BusinessDetails.Name().Value() !=
				want.GetBusinessDetails().GetName() {
			t.Errorf("got %+v, want %v", role, want)
		}
	}
}

// withWidth returns a role with a logo of that width.
func withWidth(pixels int32) *api.CredentialsRole {
	role := full()
	role.BusinessDetails.Logo.Width = new(pixels)

	return role
}

// seedRoles has right roles, and one list for each kind of fault.
func seedRoles() [][]*api.CredentialsRole {
	return [][]*api.CredentialsRole{
		nil,
		{nil},
		{short()},
		{full(), short()},
		{full(), full()},
		{withWidth(none)},
		{withWidth(-one)},
		{withWidth(maxPixels + one)},
	}
}
