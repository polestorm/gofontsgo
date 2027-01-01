# 0004 The repository stays private for now

Status: replaced by ADR 0005 (2027-01-01) · accepted 2026-12-06 (owner's decision of 2026-12-06: "for now it can be private, as the other public
ones probably do not use it"). Replaces point 4 of ADR 0002 ("public from v0.1.0").

## Context

Checked on 2026-12-06: no module in `~/Documents/Projects` other than `gofontsgo` itself (and its tools in
`tools/`) requires `github.com/polestorm/gofontsgo`. The first consumers (two private consumer applications) are private and
can fetch a private module (`GOPRIVATE`, as with the family's other private modules).

## Decision

1. `github.com/polestorm/gofontsgo` stays private, also after v0.1.0. No `gogo` topic and no entry in
   `polestorm/README.md` until a decision to make it public.
2. The repository still follows the family rules for public repositories (README with the comparison,
   methodology, raw results, signed tags), so making it public needs no rework: only the visibility change, the
   topic and the entry in `polestorm/README.md`.
3. Reason to come back to this: when a public module (e.g. `gopdfgo`, its examples or a tool) wants to import
   `gofontsgo`, it has to become public first.
