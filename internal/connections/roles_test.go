//go:build !functional && !integration

package connections_test

import (
	"math"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi/internal/connections"
	api "github.com/evcorehq/ocpiapi/connections"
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
