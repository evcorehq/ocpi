package postgres

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

// textJSON writes values that JSON can always hold: text and numbers.
func textJSON(value any) json.RawMessage {
	//nolint:errchkjson // text and numbers always have a JSON form
	text, _ := json.Marshal(value)

	return text
}

// each converts every row. No row gives nil.
func each[Row, Value any](
	rows []Row, convert func(Row) (Value, error),
) ([]Value, error) {
	var values []Value

	for _, row := range rows {
		value, err := convert(row)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

// reader collects the errors of the values that it reads.
type reader struct{ faults []error }

// required reads a column with the constructor of its type.
//
//nolint:ireturn // Value is a type, never an interface
func required[Value any](
	read *reader, column, text string, parse func(string) (Value, error),
) Value {
	value, err := parse(text)
	if err != nil {
		read.faults = append(
			read.faults, fmt.Errorf("stored %s: %w", column, err),
		)
	}

	return value
}

// optional reads a column that can be NULL.
func optional[Value any](
	read *reader,
	column string,
	text sql.NullString,
	parse func(string) (Value, error),
) *Value {
	if !text.Valid {
		return nil
	}

	return new(required(read, column, text.String, parse))
}

// built keeps the error of a constructor with several fields.
func built[Value any](read *reader) func(Value, error) Value {
	return func(value Value, err error) Value {
		if err != nil {
			read.faults = append(read.faults, err)
		}

		return value
	}
}

func readParty(read *reader, country, partyID string) ocpi230http.Party {
	return built[ocpi230http.Party](read)(
		ocpi230http.NewParty(ocpi230http.PartyFields{
			CountryCode: required(
				read, "country_code", country, ocpi230types.NewCiString2,
			),
			PartyId: required(
				read, "party_id", partyID, ocpi230types.NewCiString3,
			),
		}),
	)
}

// roleOf reads a role of another platform.
func roleOf(row gen.ConnectionRole) (ocpi230http.CredentialsRole, error) {
	var read reader

	details := built[ocpi230types.BusinessDetails](&read)(
		ocpi230types.NewBusinessDetails(ocpi230types.BusinessDetailsFields{
			Name: required(
				&read, "name", row.Name, ocpi230types.NewString100,
			),
			Website: optional(
				&read, "website", row.Website, ocpi230types.NewURL,
			),
			Logo: readLogo(&read, row),
		}),
	)

	return ocpi230http.CredentialsRole{
		Role: required(
			&read,
			"role",
			row.Role,
			ocpi230types.ParseRole,
		),
		BusinessDetails: details,
		Party:           readParty(&read, row.CountryCode, row.PartyID),
	}, errors.Join(read.faults...)
}

// readLogo reads the logo of a role, or nil if it has none.
func readLogo(read *reader, row gen.ConnectionRole) *ocpi230types.Image {
	if !row.LogoUrl.Valid {
		return nil
	}

	return new(built[ocpi230types.Image](read)(
		ocpi230types.NewImage(ocpi230types.ImageFields{
			Url: required(
				read, "logo_url", row.LogoUrl.String, ocpi230types.NewURL,
			),
			Thumbnail: optional(
				read, "logo_thumbnail", row.LogoThumbnail, ocpi230types.NewURL,
			),
			Category: required(
				read, "logo_category", row.LogoCategory.String,
				ocpi230types.ParseImageCategory,
			),
			Type: required(
				read, "logo_type", row.LogoType.String,
				ocpi230types.NewCiString4,
			),
			Width:  size(read, "logo_width", row.LogoWidth),
			Height: size(read, "logo_height", row.LogoHeight),
		}),
	))
}

// size reads a number of pixels. An int of 32 bits can't hold every number of
// the column.
func size(read *reader, column string, value sql.NullInt64) *int {
	const decimal = 10

	if !value.Valid {
		return nil
	}

	return new(required(
		read, column, strconv.FormatInt(value.Int64, decimal), strconv.Atoi,
	))
}

func countryOf(party ocpi230http.Party) string {
	return strings.ToUpper(party.CountryCode().Value())
}

func partyIDOf(party ocpi230http.Party) string {
	return strings.ToUpper(party.PartyId().Value())
}

// roleColumns has the columns of a role that the statements AddRoles and
// AddOwnRoles read from JSON.
//
//nolint:tagliatelle // the names of the columns
type roleColumns struct {
	CountryCode   string  `json:"country_code"`
	PartyID       string  `json:"party_id"`
	Role          string  `json:"role"`
	Name          string  `json:"name"`
	Website       *string `json:"website"`
	LogoURL       *string `json:"logo_url"`
	LogoThumbnail *string `json:"logo_thumbnail"`
	LogoCategory  *string `json:"logo_category"`
	LogoType      *string `json:"logo_type"`
	LogoWidth     *int    `json:"logo_width"`
	LogoHeight    *int    `json:"logo_height"`
}

// roleRow returns the columns of a role.
func roleRow(role ocpi230http.CredentialsRole) roleColumns {
	details := role.BusinessDetails
	row := roleColumns{
		CountryCode:   countryOf(role.Party),
		PartyID:       partyIDOf(role.Party),
		Role:          role.Role.String(),
		Name:          details.Name().Value(),
		Website:       textOf(details.Website()),
		LogoURL:       nil,
		LogoThumbnail: nil,
		LogoCategory:  nil,
		LogoType:      nil,
		LogoWidth:     nil,
		LogoHeight:    nil,
	}

	if logo := details.Logo(); logo != nil {
		row.LogoURL = new(logo.Url().Value())
		row.LogoThumbnail = textOf(logo.Thumbnail())
		row.LogoCategory = new(string(logo.Category()))
		row.LogoType = new(logo.Type().Value())
		row.LogoWidth, row.LogoHeight = logo.Width(), logo.Height()
	}

	return row
}

func rolesJSON(roles []ocpi230http.CredentialsRole) json.RawMessage {
	rows := make([]roleColumns, len(roles))

	for index, role := range roles {
		rows[index] = roleRow(role)
	}

	return textJSON(rows)
}

func textOf(url *ocpi230types.URL) *string {
	if url == nil {
		return nil
	}

	return new(url.Value())
}
