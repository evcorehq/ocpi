package connections

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
	api "github.com/evcorehq/ocpiapi/connections"
)

// maxPixels is the largest width and height: int(5).
const maxPixels = 99999

// none is the number for no value.
const none = 0

var (
	errRequired = errors.New("required")
	errPixels   = fmt.Errorf("want 0 to %d", maxPixels)
)

// ParseRoles returns the roles of a request. Its error is an INVALID_ARGUMENT
// that names the field.
func ParseRoles(
	sent []*api.CredentialsRole,
) ([]ocpi230http.CredentialsRole, error) {
	if len(sent) == none {
		return nil, invalid("roles", errRequired)
	}

	roles := make([]ocpi230http.CredentialsRole, none, len(sent))

	for index, role := range sent {
		read := reader{path: fmt.Sprintf("roles[%d].", index), err: nil}
		parsed := read.role(role)

		if read.err != nil {
			return nil, read.err
		}

		roles = append(roles, parsed)
	}

	err := registry.CheckRoles(roles)
	if err != nil {
		return nil, invalid("roles", err)
	}

	return roles, nil
}

// reader keeps the first error of the fields that it reads.
type reader struct {
	path string
	err  error
}

// fail keeps the error, if it is the first one.
func (r *reader) fail(field string, err error) {
	if r.err == nil && err != nil {
		r.err = invalid(r.path+field, err)
	}
}

func (r *reader) role(sent *api.CredentialsRole) ocpi230http.CredentialsRole {
	party, err := ocpi230http.NewParty(ocpi230http.PartyFields{
		CountryCode: required(
			r, "country_code", sent.GetCountryCode(), ocpi230types.NewCiString2,
		),
		PartyId: required(
			r, "party_id", sent.GetPartyId(), ocpi230types.NewCiString3,
		),
	})
	r.fail("country_code and party_id", err)

	return ocpi230http.CredentialsRole{
		Role: required(
			r,
			"role",
			sent.GetRole(),
			ocpi230types.ParseRole,
		),
		Party:           party,
		BusinessDetails: r.details(sent.GetBusinessDetails()),
	}
}

func (r *reader) details(
	sent *api.BusinessDetails,
) ocpi230types.BusinessDetails {
	const field = "business_details."

	if sent == nil {
		r.fail("business_details", errRequired)
	}

	details, err := ocpi230types.NewBusinessDetails(
		ocpi230types.BusinessDetailsFields{
			Name: required(
				r, field+"name", sent.GetName(), ocpi230types.NewString100,
			),
			Website: optional(
				r, field+"website", sent.GetWebsite(), ocpi230types.NewURL,
			),
			Logo: r.logo(sent.GetLogo()),
		},
	)
	r.fail(field, err)

	return details
}

func (r *reader) logo(sent *api.Image) *ocpi230types.Image {
	const field = "business_details.logo."

	if sent == nil {
		return nil
	}

	logo, err := ocpi230types.NewImage(ocpi230types.ImageFields{
		Url: required(r, field+"url", sent.GetUrl(), ocpi230types.NewURL),
		Thumbnail: optional(
			r, field+"thumbnail", sent.GetThumbnail(), ocpi230types.NewURL,
		),
		Category: required(
			r, field+"category", sent.GetCategory(),
			ocpi230types.ParseImageCategory,
		),
		Type: required(
			r, field+"type", sent.GetType(), ocpi230types.NewCiString4,
		),
		Width:  r.pixels(field+"width", sent.Width),
		Height: r.pixels(field+"height", sent.Height),
	})
	r.fail(field, err)

	return &logo
}

func (r *reader) pixels(field string, sent *int32) *int {
	if sent == nil {
		return nil
	}

	if *sent < none || *sent > maxPixels {
		r.fail(field, errPixels)
	}

	return new(int(*sent))
}

// required reads a field with the constructor of its type.
//
//nolint:ireturn // Value is a type, never an interface
func required[Value any](
	read *reader, field, text string, parse func(string) (Value, error),
) Value {
	if text == "" {
		read.fail(field, errRequired)
	}

	value, err := parse(text)
	read.fail(field, err)

	return value
}

// optional reads a field that can be empty.
func optional[Value any](
	read *reader, field, text string, parse func(string) (Value, error),
) *Value {
	if text == "" {
		return nil
	}

	return new(required(read, field, text, parse))
}
