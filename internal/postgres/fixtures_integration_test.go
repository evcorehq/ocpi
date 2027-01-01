//go:build !unit && !functional

package postgres_test

import (
	"database/sql"
	"testing"

	"github.com/evcorehq/ocpi/internal/postgres"
	"github.com/evcorehq/ocpi/internal/tokens"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/testkit/testdb"
)

// The tokens that the other platform sends to us.
const (
	tokenA = "token-a"
	tokenB = "token-b"
	tokenC = "token-c"
)

// The sizes of a page and of a list of roles.
const (
	none = 0
	one  = 1
)

const (
	netherlands = "NL"
	theParty    = "TNM"
	hubID       = "HUB"
	versionsURL = "https://platform.example/ocpi/versions"
	logoWidth   = 512
	logoHeight  = 256
	belgium     = "BE"
	belgianID   = "BEC"
	theirToken  = "their-token"
	unknownID   = "00000000-0000-4000-8000-000000000000"
)

// execute runs a statement of a test.
func execute(t *testing.T, database *sql.DB, statement string) {
	t.Helper()

	_, err := database.ExecContext(t.Context(), statement)
	if err != nil {
		t.Fatal(err)
	}
}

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

// storeOn returns a store on the database.
func storeOn(t *testing.T, database *sql.DB) *postgres.Store {
	t.Helper()

	return postgres.New(
		database,
		must[tokens.Sealer](t)(tokens.NewSealer([tokens.KeySize]byte{})),
	)
}

// newStore returns a store on a database of its own.
func newStore(t *testing.T) *postgres.Store {
	t.Helper()

	return storeOn(t, testdb.Pool(t))
}

func urlOf(t *testing.T, text string) ocpi230types.URL {
	t.Helper()

	return must[ocpi230types.URL](t)(ocpi230types.NewURL(text))
}

func partyOf(t *testing.T, country, party string) ocpi230http.Party {
	t.Helper()

	return must[ocpi230http.Party](t)(
		ocpi230http.NewParty(ocpi230http.PartyFields{
			CountryCode: must[ocpi230types.CiString2](t)(
				ocpi230types.NewCiString2(country),
			),
			PartyId: must[ocpi230types.CiString3](t)(
				ocpi230types.NewCiString3(party),
			),
		}),
	)
}

// roleOf returns a CPO role with only the required fields.
func roleOf(t *testing.T, country, party string) ocpi230http.CredentialsRole {
	t.Helper()

	return roleWith(t, partyOf(t, country, party),
		ocpi230types.BusinessDetailsFields{
			Name: must[ocpi230types.String100](t)(
				ocpi230types.NewString100("Operator " + party),
			),
			Website: nil,
			Logo:    nil,
		})
}

// fullRole returns a CPO role with every optional field.
func fullRole(t *testing.T, country, party string) ocpi230http.CredentialsRole {
	t.Helper()

	website := urlOf(t, "https://operator.example")
	thumbnail := urlOf(t, "https://operator.example/small.svg")
	width, height := logoWidth, logoHeight
	logo := must[ocpi230types.Image](t)(
		ocpi230types.NewImage(ocpi230types.ImageFields{
			Url:       urlOf(t, "https://operator.example/logo.svg"),
			Thumbnail: &thumbnail,
			Category:  ocpi230types.ImageCategoryOperator,
			Type: must[ocpi230types.CiString4](t)(
				ocpi230types.NewCiString4("svg"),
			),
			Width:  &width,
			Height: &height,
		}),
	)

	return roleWith(t, partyOf(t, country, party),
		ocpi230types.BusinessDetailsFields{
			Name: must[ocpi230types.String100](t)(
				ocpi230types.NewString100("Operator"),
			),
			Website: &website,
			Logo:    &logo,
		})
}

func roleWith(
	t *testing.T,
	party ocpi230http.Party,
	details ocpi230types.BusinessDetailsFields,
) ocpi230http.CredentialsRole {
	t.Helper()

	return ocpi230http.CredentialsRole{
		Role: ocpi230types.RoleCPO,
		BusinessDetails: must[ocpi230types.BusinessDetails](t)(
			ocpi230types.NewBusinessDetails(details),
		),
		Party: party,
	}
}
