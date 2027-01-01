// Package migrations holds the SQL migrations of the tables of the core. The
// core program runs them on start with [Up].
//
// A file is named NNNN_name.up.sql. Versions start at 0001 and have no gap. A
// released file never changes: a change is a new file (docs/adr/0010).
package migrations

import (
	"context"
	"database/sql"
	"embed"

	"github.com/evcorehq/ocpi/internal/migrate"
)

// Name identifies the migrations of the core. Their version is in the table
// migration_core.
const Name = "core"

//go:embed *.sql
var files embed.FS

// Up applies the missing migrations of the core to database.
func Up(ctx context.Context, database *sql.DB) error {
	//nolint:wrapcheck // the error names the migrations
	return migrate.Up(ctx, database, Name, files)
}
