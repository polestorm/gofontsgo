package main

import (
	"strings"
	"testing"
)

// TestCrossCheck: the cmap reader of package fonts and x/image/font/sfnt (a black box) give the same answer
// "the character has a glyph" for every code point of every embedded file.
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
