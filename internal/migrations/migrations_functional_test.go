//go:build !unit && !integration

package migrations_test

import (
	"path/filepath"
	"slices"
	"testing"
)

// golang-migrate skips a file with a wrong name and accepts a gap or a renamed
// file, so this list is the check (ADR 0010). Add each new migration at the
// end, and never change a released line.
func TestMigrations_FixedList(t *testing.T) {
	t.Parallel()

	want := []string{"0001_connection.up.sql"}

	got, err := filepath.Glob("*.sql")
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("files = %v (%v), want %v", got, err, want)
	}
}
