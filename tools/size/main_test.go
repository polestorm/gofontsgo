package main

import "testing"

// TestOverhead: program, który importuje jedną rodzinę, rośnie o jej pliki i najwyżej 64 KiB (kod pakietu
// fonts i to, co dokłada linker); sam pakiet fonts nie wciąga net/http (K5, ADR 0003). Buduje kilka małych
// programów, więc trwa kilka sekund.
// REQ: USE-005
func TestOverhead(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	const limit = 64 << 10
	var cs []Case
	for _, c := range cases {
		if c.Name == "fonts only" || c.Name == "notosans" || c.Name == "encodesanscondensed" {
			cs = append(cs, c)
		}
	}
	results, base, err := Measure("../..", cs)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		t.Logf("%s: growth %d, payload %d, overhead %d (base %d)", r.Case.Name, r.Growth, r.Payload, r.Overhead, base)
		if r.Overhead < 0 || r.Overhead > limit {
			t.Errorf("%s: overhead %d bytes, want 0…%d", r.Case.Name, r.Overhead, limit)
		}
	}
}
