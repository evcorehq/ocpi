package ocpiserver_test

import (
	"os"
	"testing"

	"github.com/evcorehq/ocpi/internal/migrations"
	"github.com/evcorehq/testkit/testdb"
)

// TestMain starts PostgreSQL 16 for the integration tests, and migrates their
// template database with the migrations of the core.
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrations.Up)) }
