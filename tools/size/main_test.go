package main

import "testing"

// TestOverhead: a program that imports one family grows by its files and at most 64 KiB (the code of package
// fonts and what the linker adds); package fonts alone does not pull in net/http (K5, ADR 0003). It builds a
// few small programs, so it takes a few seconds.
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
