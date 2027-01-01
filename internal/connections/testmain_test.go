package connections_test

import (
	"os"
	"testing"

	"github.com/evcorehq/ocpi/internal/migrations"
	api "github.com/evcorehq/ocpiapi/connections"
	"github.com/evcorehq/testkit/testdb"
)

const (
	theParty  = "TNM"
	maxPixels = 99999

	// none is the default page size, and the first place of a list.
	none = 0
	one  = 1
)

// TestMain starts PostgreSQL 16 for the integration tests, and migrates their
// template database with the migrations of the core.
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrations.Up)) }

// full returns a role with every field.
func full() *api.CredentialsRole {
	return &api.CredentialsRole{
		Role: "CPO", PartyId: theParty, CountryCode: "NL",
		BusinessDetails: &api.BusinessDetails{
			Name: "The Operator", Website: "https://operator.example",
			Logo: &api.Image{
				Url:       "https://operator.example/logo.png",
				Thumbnail: "https://operator.example/small.png",
				Category:  "OPERATOR", Type: "png",
				Width: new(int32(maxPixels)), Height: new(int32(maxPixels)),
			},
		},
	}
}

// short returns another role of the party, with no optional field.
func short() *api.CredentialsRole {
	role := full()
	role.Role = "EMSP"
	role.BusinessDetails.Website = ""
	role.BusinessDetails.Logo = nil

	return role
}
