package main

import (
	"os/exec"
	"strings"
	"testing"
)

// TestPDF: PDF z htmlpdf z fontami modułu ma polski tekst jako tekst w każdym kroju, a szerokości Encode Sans
// dają się wybrać obiema drogami opisanymi w ADR 0003 (K4). Wymaga pdftotext; bez niego test jest pomijany
// (CI go instaluje).
// REQ: USE-004
func TestPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	var log strings.Builder
	n, err := run("", &log)
	if err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	t.Logf("%d checks passed", n)
}
