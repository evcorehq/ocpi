package postgres

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
)

// Get returns the connection, or [registry.ErrUnknown].
func (s *Store) Get(
	ctx context.Context, connectionID string,
) (registry.Connection, error) {
	err := checkID(connectionID)
	if err != nil {
		return registry.Connection{}, err
	}

	return s.readOne(ctx,
		func(queries *gen.Queries) (gen.Connection, error) {
			return queries.GetConnection(ctx, connectionID)
		})
}

// ByToken returns the connection whose platform sends our token with the hash,
// or [registry.ErrUnknown].
func (s *Store) ByToken(
	ctx context.Context, hash registry.TokenHash,
) (registry.Connection, error) {
	return s.readOne(ctx,
		func(queries *gen.Queries) (gen.Connection, error) {
			return queries.GetConnectionByToken(ctx, hash[:])
		})
}

// readOne returns the connection that find finds, with its lists.
func (s *Store) readOne(
	ctx context.Context,
	find func(queries *gen.Queries) (gen.Connection, error),
) (registry.Connection, error) {
	const first = 0

	var found registry.Connection

	err := s.read(ctx, func(queries *gen.Queries) error {
		row, err := find(queries)
		if err != nil {
			return failed("find a connection", err)
		}

		complete, err := withLists(ctx, queries, []gen.Connection{row})
		if err != nil {
			return err
		}

		found = complete[first]

		return nil
	})

	return found, err
}

// withLists returns the connections with their roles and endpoints. It sends
// two statements for any number of connections.
func withLists(
	ctx context.Context, queries *gen.Queries, rows []gen.Connection,
) ([]registry.Connection, error) {
	connectionIDs := make([]string, len(rows))
	for index, row := range rows {
		connectionIDs[index] = row.ID
	}

	roles, err := queries.ListRoles(ctx, textJSON(connectionIDs))
	if err != nil {
		return nil, fmt.Errorf("list the roles: %w", err)
	}

	endpoints, err := queries.ListEndpoints(ctx, textJSON(connectionIDs))
	if err != nil {
		return nil, fmt.Errorf("list the endpoints: %w", err)
	}

	return join(rows, roles, endpoints)
}

// join puts each role and each endpoint in its connection.
func join(
	rows []gen.Connection,
	roles []gen.ConnectionRole,
	endpoints []gen.ConnectionEndpoint,
) ([]registry.Connection, error) {
	rolesOf := map[string][]gen.ConnectionRole{}
	for _, role := range roles {
		rolesOf[role.ConnectionID] = append(rolesOf[role.ConnectionID], role)
	}

	endpointsOf := map[string][]gen.ConnectionEndpoint{}
	for _, endpoint := range endpoints {
		endpointsOf[endpoint.ConnectionID] = append(
			endpointsOf[endpoint.ConnectionID], endpoint,
		)
	}

	return each(rows, func(row gen.Connection) (registry.Connection, error) {
		connection, err := connectionOf(row)
		if err != nil {
			return connection, err
		}

		connection.Roles, err = each(rolesOf[row.ID], roleOf)
		if err != nil {
			return connection, err
		}

		connection.Endpoints, err = each(endpointsOf[row.ID], endpointOf)

		return connection, err
	})
}

// Token returns the token that we send to the platform, or
// [registry.ErrUnknown] if there is none. It returns [tokens.ErrSealed] if the
// key is not the one that encrypted it.
func (s *Store) Token(
	ctx context.Context, connectionID string,
) (ocpi230http.CredentialsToken, error) {
	err := checkID(connectionID)
	if err != nil {
		return ocpi230http.CredentialsToken{}, err
	}

	sealed, err := gen.New(s.database).GetOutgoingToken(ctx, connectionID)
	if err != nil {
		return ocpi230http.CredentialsToken{},
			failed("find the token of the platform", err)
	}

	token, err := s.sealer.Open(connectionID, sealed)
	if err != nil {
		return token, fmt.Errorf("connection %s: %w", connectionID, err)
	}

	return token, nil
}
