package postgres

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230types"
)

// The states of our own tokens.
const (
	stateCurrent = "CURRENT"
	statePending = "PENDING"
)

// AddReceiver adds a connection that waits for the POST of the other platform.
// The hash is that of CREDENTIALS_TOKEN_A.
func (s *Store) AddReceiver(
	ctx context.Context, hash registry.TokenHash,
) (registry.Connection, error) {
	return s.add(
		ctx,
		"",
		func(queries *gen.Queries, connectionID string) error {
			return addIncoming(ctx, queries, connectionID, stateCurrent, hash)
		},
	)
}

// AddSender adds a connection for our POST to another platform. The token is
// CREDENTIALS_TOKEN_A, and the hash is that of the token in our POST. That one
// is valid at once, because the platform can call us before it answers.
func (s *Store) AddSender(
	ctx context.Context,
	versionsURL ocpi230types.URL,
	token ocpi230http.CredentialsToken,
	hash registry.TokenHash,
) (registry.Connection, error) {
	return s.add(ctx, versionsURL.Value(),
		func(queries *gen.Queries, connectionID string) error {
			err := s.addOutgoing(ctx, queries, connectionID, token)
			if err != nil {
				return err
			}

			return addIncoming(ctx, queries, connectionID, statePending, hash)
		})
}

// add adds a pending connection with the tokens that addTokens writes.
func (s *Store) add(
	ctx context.Context,
	versionsURL string,
	addTokens func(queries *gen.Queries, connectionID string) error,
) (registry.Connection, error) {
	var added registry.Connection

	err := s.write(ctx, func(queries *gen.Queries) error {
		row, err := queries.AddConnection(ctx, versionsURL)
		if err != nil {
			return fmt.Errorf("add a connection: %w", err)
		}

		added, err = connectionOf(row)
		if err != nil {
			return err
		}

		return addTokens(queries, row.ID)
	})

	return added, err
}

func addIncoming(
	ctx context.Context,
	queries *gen.Queries,
	connectionID, state string,
	hash registry.TokenHash,
) error {
	return failed("add our token", queries.AddIncomingToken(
		ctx, gen.AddIncomingTokenParams{
			ConnectionID: connectionID, State: state, Hash: hash[:],
		},
	))
}

func (s *Store) addOutgoing(
	ctx context.Context,
	queries *gen.Queries,
	connectionID string,
	token ocpi230http.CredentialsToken,
) error {
	return failed("add the token of the platform", queries.AddOutgoingToken(
		ctx, gen.AddOutgoingTokenParams{
			ConnectionID: connectionID,
			Sealed:       s.sealer.Seal(connectionID, token),
		},
	))
}

// Remove removes a connection in any state, or returns [registry.ErrUnknown].
func (s *Store) Remove(ctx context.Context, connectionID string) error {
	err := checkID(connectionID)
	if err != nil {
		return err
	}

	return remove(ctx, gen.New(s.database), connectionID)
}

func remove(
	ctx context.Context, queries *gen.Queries, connectionID string,
) error {
	const none = 0

	removed, err := queries.DeleteConnection(ctx, connectionID)
	if err == nil && removed == none {
		return registry.ErrUnknown
	}

	return failed("delete the connection", err)
}
