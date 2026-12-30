package main

import (
	"os/exec"
	"strings"
	"testing"
)

// TestPDF: a PDF from htmlpdf with the fonts of the module has Polish text as text in every face, and the
// widths of Encode Sans can be chosen both ways described in ADR 0003 (K4). Needs pdftotext; without it the
// test is skipped (CI installs it).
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
