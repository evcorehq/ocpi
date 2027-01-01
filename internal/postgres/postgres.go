// Package postgres stores the connections to other platforms in PostgreSQL.
//
// A [Store] has one method for each step of the Credentials module and of the
// connections service. Each change locks the row of its connection, so two
// changes of one connection never mix. The rules are in docs/data-model.md.
//
// sqlc generates the package gen from the files in queries (docs/adr/0022).
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi/internal/postgres/gen"
	"github.com/evcorehq/ocpi/internal/registry"
	"github.com/evcorehq/ocpi/internal/tokens"
)

// Store reads and changes the connections. Build it with [New]. It is safe for
// concurrent use.
type Store struct {
	database *sql.DB
	sealer   tokens.Sealer
}

// New returns a store on the database, which needs the migrations of the core.
// The sealer encrypts the tokens of other platforms.
func New(database *sql.DB, sealer tokens.Sealer) *Store {
	return &Store{database: database, sealer: sealer}
}

// read runs the work in a transaction that sees one state of the database, so
// the roles and the endpoints belong to the same registration.
func (s *Store) read(
	ctx context.Context, work func(queries *gen.Queries) error,
) error {
	return s.transact(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead, ReadOnly: true,
	}, work)
}

// write runs the work in a transaction.
func (s *Store) write(
	ctx context.Context, work func(queries *gen.Queries) error,
) error {
	return s.transact(ctx, nil, work)
}

func (s *Store) transact(
	ctx context.Context,
	options *sql.TxOptions,
	work func(queries *gen.Queries) error,
) error {
	transaction, err := s.database.BeginTx(ctx, options)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	err = work(gen.New(transaction))
	if err != nil {
		// A failed rollback adds nothing: the database ends the transaction
		// when its connection closes.
		_ = transaction.Rollback()

		return err
	}

	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// failed names the step that failed. No row means that the connection or the
// token does not exist.
func failed(step string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return registry.ErrUnknown
	default:
		return fmt.Errorf("%s: %w", step, err)
	}
}
