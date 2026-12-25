//go:build !unit && !integration

package obligations_test

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/evcorehq/ocpi-core/internal/obligations"
)

// moduleRoot is the root of the module, seen from this package.
const moduleRoot = "../.."

const (
	rule     = "one active token per party"
	dir      = "internal/party"
	testName = "TestRotate_Concurrent"
	testFile = dir + "/party_integration_test.go"
)

// Every obligation of the registry names a test that exists.
func TestAll_TestsExist(t *testing.T) {
	t.Parallel()

	missing, err := obligations.Missing(
		os.DirFS(moduleRoot), obligations.All(),
	)
	if err != nil {
		t.Fatalf("Missing: %v", err)
	}

	for _, obligation := range missing {
		t.Errorf("%s: no integration test %s in %s",
			obligation.Rule, obligation.Test, obligation.Dir)
	}
}

func TestMissing(t *testing.T) {
	t.Parallel()

	recorded := []obligations.Obligation{{
		Kind: obligations.Invariant, Rule: rule, Dir: dir, Test: testName,
	}}

	tests := map[string]struct {
		file     string
		declared string
		want     []obligations.Obligation
	}{
		"present":     {testFile, testName, nil},
		"renamed":     {testFile, "TestOther", recorded},
		"a method":    {testFile, "(s) " + testName, recorded},
		"wrong level": {dir + "/party_test.go", testName, recorded},
		"wrong dir":   {"party_integration_test.go", testName, recorded},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			content := "package party\n\nfunc " + test.declared + "() {}\n"

			got, err := obligations.Missing(
				source(test.file, content),
				recorded,
			)
			if err != nil || !slices.Equal(got, test.want) {
				t.Errorf("Missing = %v (%v), want %v", got, err, test.want)
			}
		})
	}
}

func TestMissing_SourceThatDoesNotParse(t *testing.T) {
	t.Parallel()

	_, err := obligations.Missing(source(testFile, "not Go"),
		[]obligations.Obligation{{
			Kind: obligations.Listing, Rule: rule, Dir: dir, Test: testName,
		}})
	if !errors.Is(err, obligations.ErrSource) {
		t.Errorf("Missing: error %v, want ErrSource", err)
	}
}

func source(name, content string) fs.FS {
	file := new(fstest.MapFile)
	file.Data = []byte(content)

	return fstest.MapFS{name: file}
}
