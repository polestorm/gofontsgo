# Test log

Entries are appended, never edited. Fuzzing is counted in core-hours per fuzzer (see the family rules).

## v0.1.0 — 2026-12-30

Released from the commit tagged `v0.1.0`. The library code is the code fuzzed in the campaign on `3957190`
(later commits changed tools, tests, the API snapshot and documentation). Before tagging, on 2026-12-30:
`gofmt`, `go vet ./...`, `go test ./...` and the tests of `tools/fetchfonts`, `tools/pdfcheck`,
`tools/size` and `tools/compare` pass locally (darwin/arm64, Go 1.27.5). CI did not run: the account's Actions
quota for private repositories was used up. Fuzzing of this version: 24 core-hours of `FuzzCmap`, longest run
4 h wall clock (below). No dependencies on other modules of the family.

- 2027-01-01, commit `c00a959` (the library code of v0.1.0, documentation translated): first CI run after the
  repository became public, full matrix, manual run [53160524889](https://github.com/polestorm/gofontsgo/actions/runs/53160524889):
  Linux, macOS and Windows with Go 1.26 and stable, 6 of 6 jobs pass.

## Before v0.1.0

- 2026-12-06, stage 0: repository tests only (requirements coverage, imports); no library code yet.
- 2026-12-06, stage 1 (before the first commit): unit tests pass locally (darwin/arm64, Go 1.26.6); all 15
  embedded files read by the `cmap` parser, coverage as declared; `tools/fetchfonts` downloaded all 18 files
  (15 fonts, 3 licences) and matched every SHA-256.
- 2026-12-06, stage 2 (after `4b730df`, before its commit): `tools/pdfcheck` with gopdfgo v0.1.1 and
  pdftotext 26.10.0, 33 checks passed ([raw output](results/pdfcheck.txt)); `tools/size`
  ([raw output](results/size.md)).
- 2026-12-06, stage 3 (after `3957190`): `tools/compare` — the `cmap` parser and `golang.org/x/image/font/sfnt`
  v0.48.0 agree on all 1,112,064 code points of each of the 15 files ([raw output](results/compare.md)).

## Fuzzing

No campaign yet; criterion K3 asks for at least 24 core-hours of `FuzzCmap` before v0.1.0.

- 2026-12-06, stage 1 code (before the first commit): a check, not a campaign — `FuzzCmap` locally on the
  owner's Mac, 60 s wall clock, `-parallel 2`, coverage-guided, 10.2 M executions, 75 new inputs (not kept),
  no failures.
- 2026-12-06 13:46: campaign queued — `FuzzCmap` on commit `3957190`, Mac mini M6 (darwin/arm64), 6 processes ×
  4 h wall clock = 24 core-hours; starts when the job before it ends (about 01:36 on 2026-12-07).
- 2026-12-07 01:36 – 05:36: the campaign queued above — `FuzzCmap` on commit `3957190`, Mac mini M6 (Apple M6,
  darwin/arm64, Go 1.26.6), 6 processes, 4 h wall clock, 24 core-hours, coverage-guided, 4,544,518,265
  executions, 88 new inputs, no failures. Recorded on 2026-12-11; the library code has not changed since.
