// Package project holds the tests of the whole repository rather than of one package: requirement coverage,
// the library's imports and the API snapshots. The package has only test files; paths in the tests are
// relative to the repository root, which TestMain changes to. Model: gonbpratesgo.
package project

import (
	"os"
	"path/filepath"
	"testing"
)

// root is the repository root as an absolute path.
var root string

func TestMain(m *testing.M) {
	var err error
	if root, err = filepath.Abs("../.."); err != nil {
		panic(err)
	}
	if err := os.Chdir(root); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
