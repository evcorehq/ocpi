package postgres

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
)

// Renew adds the token that our PUT sends. The old token stays valid until the
// PUT succeeds. It returns:
//   - [registry.ErrNotRegistered] if the connection is not complete.
//   - [registry.ErrRenewing] if another PUT is running.
//   - [registry.ErrUnknown] if there is no such connection.
func (s *Store) Renew(
	ctx context.Context, connectionID string, hash registry.TokenHash,
) error {
	return s.change(
		ctx, connectionID,
		registry.StatusRegistered, registry.ErrNotRegistered,
		func(queries *gen.Queries) error {
			isRunning, err := queries.HasNewPendingToken(ctx, connectionID)
			if err != nil {
				return fmt.Errorf("find a renewal: %w", err)
			}

			if isRunning {
				return registry.ErrRenewing
			}

			return addIncoming(ctx, queries, connectionID, statePending, hash)
		},
	)
}

// CancelRenewal removes the token of a PUT that the other platform refused.
func (s *Store) CancelRenewal(
	ctx context.Context, connectionID string, hash registry.TokenHash,
) error {
	err := checkID(connectionID)
	if err != nil {
		return err
	}

	return failed("delete the token of the renewal",
		gen.New(s.database).DeletePendingToken(ctx,
			gen.DeletePendingTokenParams{
				ConnectionID: connectionID, Hash: hash[:],
			}))
}

// Unregister removes a registered connection, for the DELETE of the other
// platform. It returns:
//   - [registry.ErrNotRegistered] if the connection is not complete.
//   - [registry.ErrUnknown] if the connection or the used token is gone.
func (s *Store) Unregister(
	ctx context.Context, connectionID string, used registry.TokenHash,
) error {
	return s.change(
		ctx, connectionID,
		registry.StatusRegistered, registry.ErrNotRegistered,
		func(queries *gen.Queries) error {
			err := wantToken(ctx, queries, connectionID, used)
			if err != nil {
				return err
			}

			return remove(ctx, queries, connectionID)
		},
	)
}
