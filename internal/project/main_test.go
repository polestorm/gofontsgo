// Package project trzyma testy całego repozytorium, a nie jednego pakietu: pokrycie wymagań i importy
// biblioteki, a od etapu 1 także wzorce API i katalog błędów. Pakiet ma tylko pliki testów; ścieżki w testach
// są liczone od katalogu głównego repozytorium, do którego TestMain przechodzi. Wzór: gonbpratesgo.
package project

import (
	"os"
	"path/filepath"
	"testing"
)

// root to katalog główny repozytorium jako ścieżka bezwzględna.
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
