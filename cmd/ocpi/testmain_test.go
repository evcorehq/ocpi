package main

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/evcorehq/testkit/testdb"
)

// TestMain starts PostgreSQL 16 for the integration tests. The program migrates
// each database itself.
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, none)) }

func none(context.Context, *sql.DB) error { return nil }
