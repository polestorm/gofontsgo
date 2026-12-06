# Test log

Entries are appended, never edited. Fuzzing is counted in core-hours per fuzzer (see the family rules).

## Unreleased

- 2026-12-06, stage 0: repository tests only (requirements coverage, imports); no library code yet.
- 2026-12-06, stage 1 (before the first commit): unit tests pass locally (darwin/arm64, Go 1.26.6); all 15
  embedded files read by the `cmap` parser, coverage as declared; `tools/fetchfonts` downloaded all 18 files
  (15 fonts, 3 licences) and matched every SHA-256.
- 2026-12-06, stage 2 (after `4b730df`, before its commit): `tools/pdfcheck` with gopdfgo v0.1.1 and
  pdftotext 26.10.0, 33 checks passed ([raw output](results/pdfcheck.txt)); `tools/size`
  ([raw output](results/size.md)).

## Fuzzing

No campaign yet; criterion K3 asks for at least 24 core-hours of `FuzzCmap` before v0.1.0.

- 2026-12-06, stage 1 code (before the first commit): a check, not a campaign — `FuzzCmap` locally on the
  owner's Mac, 60 s wall clock, `-parallel 2`, coverage-guided, 10.2 M executions, 75 new inputs (not kept),
  no failures.
