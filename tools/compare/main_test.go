package main

import (
	"strings"
	"testing"
)

// TestCrossCheck: parser cmap pakietu fonts i x/image/font/sfnt (czarna skrzynka) dają tę samą odpowiedź
// „znak ma glif” dla każdego punktu kodowego każdego osadzonego pliku.
// REQ: CMAP-006
func TestCrossCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("checks 1.1 million code points per file")
	}
	var b strings.Builder
	if err := run(&b); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
}
