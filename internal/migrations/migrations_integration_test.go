//go:build !unit && !functional

package migrations_test

import (
	"database/sql"
	"errors"
	"maps"
	"strconv"
	"sync"
	"testing"

	"github.com/evcorehq/ocpi/internal/migrations"
	"github.com/evcorehq/testkit/testdb"
	"github.com/jackc/pgx/v5/pgconn"
)

//nolint:gosec // the statements hold no secret
const (
	// The PostgreSQL error codes of a broken CHECK and of a broken UNIQUE.
	checkViolation  = "23514"
	uniqueViolation = "23505"
	accepted        = ""

	addConnection = `
		INSERT INTO connection
			(id, status, versions_url, ocpi_version, created_at)
		VALUES ('00000000-0000-4000-8000-000000000001', 'PENDING', '', '',
			now())`
	addToken = `
		INSERT INTO credentials_token
			(connection_id, direction, state, hash, sealed, created_at)
		SELECT id, `
	fromConnection = `, now() FROM connection`
)

// Up on a database that has every migration applies nothing.
func TestUp_AgainChangesNothing(t *testing.T) {
	t.Parallel()

	err := migrations.Up(t.Context(), testdb.Pool(t))
	if err != nil {
		t.Errorf("Up: %v", err)
	}
}

// The database refuses a row that the code must never write.
func TestTables_Refuse(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		statement string
		want      string
	}{
		"registered without a version": {
			`UPDATE connection SET status = 'REGISTERED'`, checkViolation,
		},
		"half a Hub": {
			`UPDATE connection SET hub_party_id = 'HUB'`, checkViolation,
		},
		"a party in lower case": {
			`INSERT INTO own_role (country_code, party_id, role, position, name)
			VALUES ('nl', 'TNM', 'CPO', 1, 'x')`, checkViolation,
		},
		"a token of another platform without encryption": {
			addToken + `'OUTGOING', 'CURRENT', sha256('a'), NULL` +
				fromConnection, checkViolation,
		},
		"our token as text": {
			addToken + `'INCOMING', 'CURRENT', NULL, 'a'::bytea` +
				fromConnection, checkViolation,
		},
		"a second current token": {
			addToken + `'INCOMING', 'CURRENT', sha256('b'), NULL` +
				fromConnection, uniqueViolation,
		},
		"a pending token": {
			addToken + `'INCOMING', 'PENDING', sha256('b'), NULL` +
				fromConnection, accepted,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			database := oneToken(t)

			if code := execute(t, database, test.statement); code != test.want {
				t.Errorf("code %q, want %q", code, test.want)
			}
		})
	}
}

// Of several writers that add a current token at once, one succeeds
// (docs/data-model.md).
func TestTables_OneCurrentToken(t *testing.T) {
	t.Parallel()

	const (
		writers = 8
		winners = 1
	)

	var (
		database = testdb.Pool(t)
		codes    = make(chan string, writers)
		group    sync.WaitGroup
	)

	execute(t, database, addConnection)

	for writer := range writers {
		token := addToken + `'INCOMING', 'CURRENT', sha256('` +
			strconv.Itoa(writer) + `'), NULL` + fromConnection

		group.Go(func() { codes <- execute(t, database, token) })
	}

	group.Wait()
	close(codes)

	count := map[string]int{}
	for code := range codes {
		count[code]++
	}

	want := map[string]int{
		accepted:        winners,
		uniqueViolation: writers - winners,
	}
	if !maps.Equal(count, want) {
		t.Errorf("the codes are %v, want %v", count, want)
	}
}

// oneToken returns a database with a connection and its current token.
func oneToken(t *testing.T) *sql.DB {
	t.Helper()

	database := testdb.Pool(t)

	for _, statement := range []string{
		addConnection,
		addToken + `'INCOMING', 'CURRENT', sha256('a'), NULL` +
			fromConnection,
	} {
		if code := execute(t, database, statement); code != accepted {
			t.Fatalf("%s: code %s", statement, code)
		}
	}

	return database
}

// execute runs the statement and returns the code of its error.
func execute(t *testing.T, database *sql.DB, statement string) string {
	t.Helper()

	_, err := database.ExecContext(t.Context(), statement)
	if err == nil {
		return accepted
	}

	var refused *pgconn.PgError
	if !errors.As(err, &refused) {
		t.Errorf("%s: %v", statement, err)

		return err.Error()
	}

	return refused.Code
}
