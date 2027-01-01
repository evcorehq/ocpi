// Package obligations is the registry of the tests that the testing policy
// asks for by name (docs/testing.md section 8): the concurrent-writer test
// of each serialized invariant, and the query-count test of each listing
// that grows with party data.
//
// A change that adds an invariant or a listing adds its row to [All]. The
// test of this package fails when a recorded test no longer exists.
package obligations

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
)

// Kind is why a test is owed.
type Kind string

const (
	// Invariant is a rule that must hold with concurrent writers. It owes a
	// test that races them on PostgreSQL.
	Invariant Kind = "invariant"
	// Listing is a list that grows with party data. It owes a test that
	// counts its statements.
	Listing Kind = "listing"
)

// ErrSource is returned by [Missing] when it cannot read a test file.
var ErrSource = errors.New("cannot read the test source")

// testFiles matches the integration test files of a package: both kinds of
// obligation are proven on PostgreSQL.
const testFiles = "*_integration_test.go"

// Obligation is one test that must exist.
type Obligation struct {
	Kind Kind
	// Rule says what the test proves.
	Rule string
	// Dir is the folder of the test, from the root of the module.
	Dir string
	// Test is the name of the test function.
	Test string
}

// storeDir is the folder of the PostgreSQL store.
const storeDir = "internal/postgres"

// All returns every recorded obligation.
func All() []Obligation {
	return []Obligation{
		{
			Kind: Invariant,
			Rule: "core instances that start at once apply a migration once",
			Dir:  "internal/migrate",
			Test: "TestUp_ConcurrentRunnersApplyOnce",
		},
		{
			Kind: Invariant,
			Rule: "a connection has one current token in each direction",
			Dir:  "internal/migrations",
			Test: "TestTables_OneCurrentToken",
		},
		{
			Kind: Invariant,
			Rule: "a change of our own roles replaces the whole list",
			Dir:  storeDir,
			Test: "TestSetOwnRoles_AtTheSameTime",
		},
		{
			Kind: Invariant,
			Rule: "one CREDENTIALS_TOKEN_A registers one platform",
			Dir:  storeDir,
			Test: "TestRegister_OneWinner",
		},
		{
			Kind: Invariant,
			Rule: "one renewal of a connection runs at a time",
			Dir:  storeDir,
			Test: "TestRenew_OneRuns",
		},
		{
			Kind: Listing,
			Rule: "a page of connections costs the same for any size",
			Dir:  storeDir,
			Test: "TestListConnections_Statements",
		},
	}
}

// Missing returns the obligations whose test is not in the integration test
// files of its folder. The root of module is the root of the Go module.
func Missing(module fs.FS, recorded []Obligation) ([]Obligation, error) {
	var missing []Obligation

	for _, obligation := range recorded {
		found, err := declares(module, obligation)
		if err != nil {
			return nil, err
		}

		if !found {
			missing = append(missing, obligation)
		}
	}

	return missing, nil
}

func declares(module fs.FS, obligation Obligation) (bool, error) {
	names, err := fs.Glob(module, path.Join(obligation.Dir, testFiles))
	if err != nil {
		return false, sourceError(err)
	}

	for _, name := range names {
		file, err := parse(module, name)
		if err != nil {
			return false, err
		}

		if declaresFunc(file, obligation.Test) {
			return true, nil
		}
	}

	return false, nil
}

func parse(module fs.FS, name string) (*ast.File, error) {
	source, err := fs.ReadFile(module, name)
	if err != nil {
		return nil, sourceError(err)
	}

	file, err := parser.ParseFile(
		token.NewFileSet(), name, source, parser.SkipObjectResolution,
	)
	if err != nil {
		return nil, sourceError(err)
	}

	return file, nil
}

func sourceError(err error) error {
	return fmt.Errorf("%w: %w", ErrSource, err)
}

func declaresFunc(file *ast.File, name string) bool {
	for _, declaration := range file.Decls {
		function, isFunc := declaration.(*ast.FuncDecl)
		if isFunc && function.Recv == nil && function.Name.Name == name {
			return true
		}
	}

	return false
}
