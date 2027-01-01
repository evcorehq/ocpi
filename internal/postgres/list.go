package postgres

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

// firstID is before the ID of every connection.
const firstID = "00000000-0000-0000-0000-000000000000"

// none is the length of an empty list.
const none = 0

// List returns at most limit connections after the position, the oldest one
// first.
func (s *Store) List(
	ctx context.Context, after registry.Position, limit int32,
) ([]registry.Connection, error) {
	after.ID = cmp.Or(after.ID, firstID)

	err := checkID(after.ID)
	if err != nil {
		return nil, err
	}

	var page []registry.Connection

	err = s.read(ctx, func(queries *gen.Queries) error {
		rows, err := queries.ListConnections(ctx, gen.ListConnectionsParams{
			AfterCreatedAt: after.CreatedAt,
			AfterID:        after.ID,
			MaxConnections: limit,
		})
		if err != nil {
			return fmt.Errorf("list the connections: %w", err)
		}

		page, err = withLists(ctx, queries, rows)

		return err
	})

	return page, err
}

// FindParty returns the first connection that [registry.Best] finds for the
// party, or [registry.ErrUnknown]. Its Roles are only those of the party.
func (s *Store) FindParty(
	ctx context.Context, party ocpi230http.Party,
) (registry.Connection, error) {
	const first = 0

	var found registry.Connection

	err := s.read(ctx, func(queries *gen.Queries) error {
		best, err := bestOf(ctx, queries, party)
		if err != nil {
			return err
		}

		found, err = withParty(ctx, queries, best[first], party)

		return err
	})

	return found, err
}

// FindEndpoint returns the first endpoint of the module and the interface in
// the connections that [registry.Best] finds for the party, or
// [registry.ErrUnknown].
func (s *Store) FindEndpoint(
	ctx context.Context,
	party ocpi230http.Party,
	identifier ocpi230http.ModuleID,
	role ocpi230http.InterfaceRole,
) (registry.Route, error) {
	var route registry.Route

	err := s.read(ctx, func(queries *gen.Queries) error {
		best, err := bestOf(ctx, queries, party)
		if err != nil {
			return err
		}

		endpoints, err := queries.FindEndpoints(ctx, gen.FindEndpointsParams{
			ConnectionIds: idsJSON(best),
			Identifier:    string(identifier),
			Role:          string(role),
		})
		if err != nil {
			return fmt.Errorf("find an endpoint: %w", err)
		}

		route, err = firstRoute(best, endpoints)

		return err
	})

	return route, err
}

// bestOf returns the connections for the party without their lists, at least
// one.
func bestOf(
	ctx context.Context, queries *gen.Queries, party ocpi230http.Party,
) ([]registry.Connection, error) {
	rows, err := queries.ListConnectionsOfParty(
		ctx, gen.ListConnectionsOfPartyParams{
			CountryCode: countryOf(party), PartyID: partyIDOf(party),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list the connections of a party: %w", err)
	}

	candidates, err := each(rows, connectionOf)
	if err != nil {
		return nil, err
	}

	best := registry.Best(candidates, party)
	if len(best) == none {
		return nil, registry.ErrUnknown
	}

	return best, nil
}

// firstRoute returns the endpoint of the first connection that has one.
func firstRoute(
	connections []registry.Connection, endpoints []gen.ConnectionEndpoint,
) (registry.Route, error) {
	for _, connection := range connections {
		for _, row := range endpoints {
			if row.ConnectionID != connection.ID {
				continue
			}

			endpoint, err := endpointOf(row)

			return registry.Route{
				ConnectionID: connection.ID,
				Version:      connection.OcpiVersion,
				Endpoint:     endpoint,
			}, err
		}
	}

	var nothing registry.Route

	return nothing, registry.ErrUnknown
}

func idsJSON(connections []registry.Connection) json.RawMessage {
	ids := make([]string, none, len(connections))
	for _, connection := range connections {
		ids = append(ids, connection.ID)
	}

	return textJSON(ids)
}

// withParty adds the roles of the party and all endpoints to the connection.
func withParty(
	ctx context.Context,
	queries *gen.Queries,
	connection registry.Connection,
	party ocpi230http.Party,
) (registry.Connection, error) {
	roles, err := queries.ListRolesOfParty(ctx, gen.ListRolesOfPartyParams{
		ConnectionID: connection.ID,
		CountryCode:  countryOf(party),
		PartyID:      partyIDOf(party),
	})
	if err != nil {
		return connection, fmt.Errorf("list the roles of a party: %w", err)
	}

	connection.Roles, err = each(roles, roleOf)
	if err != nil {
		return connection, err
	}

	endpoints, err := queries.ListEndpoints(
		ctx, textJSON([]string{connection.ID}),
	)
	if err != nil {
		return connection, fmt.Errorf("list the endpoints: %w", err)
	}

	connection.Endpoints, err = each(endpoints, endpointOf)

	return connection, err
}
