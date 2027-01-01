package postgres

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
)

// Register completes a pending connection. It returns:
//   - [registry.ErrRegistered] if the connection is complete already.
//   - [registry.ErrUnknown] if the connection or the used token is gone.
func (s *Store) Register(
	ctx context.Context, registration registry.Registration,
) error {
	return s.save(
		ctx, registration, registry.StatusPending, registry.ErrRegistered,
	)
}

// Update changes the credentials of a registered connection. It returns:
//   - [registry.ErrNotRegistered] if the connection is not complete.
//   - [registry.ErrUnknown] if the connection or the used token is gone.
func (s *Store) Update(
	ctx context.Context, registration registry.Registration,
) error {
	return s.save(
		ctx, registration, registry.StatusRegistered, registry.ErrNotRegistered,
	)
}

// save replaces the connection, which must have the status.
func (s *Store) save(
	ctx context.Context,
	registration registry.Registration,
	want registry.Status,
	otherwise error,
) error {
	err := registry.CheckRoles(registration.Platform.Roles)
	if err != nil {
		return fmt.Errorf("save a registration: %w", err)
	}

	return s.change(ctx, registration.ConnectionID, want, otherwise,
		func(queries *gen.Queries) error {
			err := wantToken(
				ctx, queries, registration.ConnectionID, registration.Used,
			)
			if err != nil {
				return err
			}

			return s.replace(ctx, queries, registration)
		})
}

// change locks the connection and runs the work, if the connection has the
// status. If not, it returns the error otherwise.
func (s *Store) change(
	ctx context.Context,
	connectionID string,
	want registry.Status,
	otherwise error,
	work func(queries *gen.Queries) error,
) error {
	err := checkID(connectionID)
	if err != nil {
		return err
	}

	return s.write(ctx, func(queries *gen.Queries) error {
		status, err := queries.LockConnection(ctx, connectionID)
		if err != nil {
			return failed("lock the connection", err)
		}

		if registry.Status(status) != want {
			return otherwise
		}

		return work(queries)
	})
}

// wantToken returns [registry.ErrUnknown] if the connection no longer has the
// token: another change came first.
func wantToken(
	ctx context.Context,
	queries *gen.Queries,
	connectionID string,
	hash registry.TokenHash,
) error {
	hasToken, err := queries.HasToken(ctx, gen.HasTokenParams{
		ConnectionID: connectionID, Hash: hash[:],
	})
	if err == nil && !hasToken {
		return registry.ErrUnknown
	}

	return failed("find our token", err)
}

// replace writes the registration over the connection.
func (s *Store) replace(
	ctx context.Context,
	queries *gen.Queries,
	registration registry.Registration,
) error {
	connectionID := registration.ConnectionID
	hub := hubColumns(registration.Platform.HubParty)

	err := queries.RegisterConnection(ctx, gen.RegisterConnectionParams{
		ID:             connectionID,
		VersionsUrl:    registration.Platform.Url.Value(),
		OcpiVersion:    registration.Version.String(),
		HubCountryCode: hub.country,
		HubPartyID:     hub.partyID,
	})
	if err != nil {
		return fmt.Errorf("change the connection: %w", err)
	}

	err = replaceLists(ctx, queries, registration)
	if err != nil {
		return err
	}

	err = queries.DeleteTokens(ctx, connectionID)
	if err != nil {
		return fmt.Errorf("delete the old tokens: %w", err)
	}

	err = addIncoming(
		ctx, queries, connectionID, stateCurrent, registration.Incoming,
	)
	if err != nil {
		return err
	}

	return s.addOutgoing(
		ctx, queries, connectionID, registration.Platform.Token,
	)
}

// replaceLists replaces the roles and the endpoints.
func replaceLists(
	ctx context.Context,
	queries *gen.Queries,
	registration registry.Registration,
) error {
	connectionID := registration.ConnectionID

	err := queries.DeleteRoles(ctx, connectionID)
	if err != nil {
		return fmt.Errorf("delete the old roles: %w", err)
	}

	err = queries.AddRoles(ctx, gen.AddRolesParams{
		ConnectionID: connectionID,
		Roles:        rolesJSON(registration.Platform.Roles),
	})
	if err != nil {
		return fmt.Errorf("add the roles: %w", err)
	}

	err = queries.DeleteEndpoints(ctx, connectionID)
	if err != nil {
		return fmt.Errorf("delete the old endpoints: %w", err)
	}

	return failed("add the endpoints", queries.AddEndpoints(
		ctx, gen.AddEndpointsParams{
			ConnectionID: connectionID,
			Endpoints:    endpointsJSON(registration.Endpoints),
		},
	))
}
