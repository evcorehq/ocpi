package postgres

import (
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

// connectionOf reads a connection without its lists.
func connectionOf(row gen.Connection) (registry.Connection, error) {
	var (
		read reader
		hub  *ocpi230http.Party
	)

	if row.HubCountryCode.Valid {
		hub = new(readParty(
			&read, row.HubCountryCode.String, row.HubPartyID.String,
		))
	}

	return registry.Connection{
		ID:          row.ID,
		Status:      registry.Status(row.Status),
		VersionsURL: row.VersionsUrl,
		OcpiVersion: ocpi230http.VersionNumber(row.OcpiVersion),
		Hub:         hub,
		Roles:       nil,
		Endpoints:   nil,
		CreatedAt:   row.CreatedAt,
	}, errors.Join(read.faults...)
}

func endpointOf(row gen.ConnectionEndpoint) (ocpi230http.Endpoint, error) {
	var read reader

	return ocpi230http.Endpoint{
		Identifier: ocpi230http.ModuleID(row.Identifier),
		Role:       ocpi230http.InterfaceRole(row.Role),
		Url:        required(&read, "url", row.Url, ocpi230types.NewURL),
	}, errors.Join(read.faults...)
}

// stored is a party as the database has it: in upper case, or NULL.
type stored struct{ country, partyID sql.NullString }

func hubColumns(hub *ocpi230http.Party) stored {
	if hub == nil {
		var none stored

		return none
	}

	return stored{
		country: sql.NullString{String: countryOf(*hub), Valid: true},
		partyID: sql.NullString{String: partyIDOf(*hub), Valid: true},
	}
}

// endpointColumns has the columns of an endpoint that the statement
// AddEndpoints reads from JSON.
type endpointColumns struct {
	Identifier string `json:"identifier"`
	Role       string `json:"role"`
	URL        string `json:"url"`
}

func endpointsJSON(endpoints []ocpi230http.Endpoint) json.RawMessage {
	rows := make([]endpointColumns, len(endpoints))

	for index, endpoint := range endpoints {
		rows[index] = endpointColumns{
			Identifier: string(endpoint.Identifier),
			Role:       string(endpoint.Role),
			URL:        endpoint.Url.Value(),
		}
	}

	return textJSON(rows)
}

// idPattern is the form of a UUID that PostgreSQL returns. The core gives no
// other form to anybody.
var idPattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

// checkID returns [registry.ErrUnknown] for an ID that no connection can have.
func checkID(connectionID string) error {
	if !idPattern.MatchString(connectionID) {
		return registry.ErrUnknown
	}

	return nil
}
