# Tests and measurements

Every number with its date, commit and method.

| Date | Commit | Result | Method |
|---|---|---|---|
| 2026-12-06 | (before the first commit) | stage 0: 2 accepted requirements with tests (API-001, API-002), the rest draft; no library code | `go vet ./...`, `go test ./...` (Go 1.26.6, darwin/arm64) |
| 2026-12-06 | (before the first commit) | stage 1: 13 accepted requirements with tests, 7 drafts; 15 font files (4.4 MB) + 3 OFL.txt match the manifest; coverage: every face Polish, Punctuation, Currency; Latin1 all but Noto Sans Mono (no U+00AD) | `go test ./...`; `tools/fetchfonts -write` |
| 2026-12-06 | (before the first commit) | `FuzzCmap` 60 s, `-parallel 2`: 10.2 M executions, 0 failures | `go test -fuzz=FuzzCmap -fuzztime=60s -parallel 2 ./fonts` (owner's Mac, a check, not a campaign) |
| 2026-12-06 | after `4b730df` (stage 2 changes before their commit) | stage 2: 18 accepted requirements with tests, 2 drafts; `pdfcheck` 33/33 (text of 15 faces, choice of 9 Encode Sans faces both ways, ADR 0003); size: `fonts` alone +16.6 KB, a family = its files + 16.5–26.6 KB, `fontserver` +1.75 MB (`net/http`) | `tools/pdfcheck` (gopdfgo v0.1.1, pdftotext 26.10.0), `tools/size` (go1.26.6 darwin/arm64); `docs/results/` |
| 2026-12-06 | after `3957190` (stage 3 changes before their commit) | CMAP-006: the `cmap` parser and `x/image/font/sfnt` (v0.48.0, a black box) agree on 1,112,064 code points × 15 files; coverage: gofontsgo 14/15 faces all four sets, gofont 12/12 | `tools/compare`; `docs/results/compare.md` |
| 2026-12-30 | `2d39bf4` (v0.1.0) | all 20 requirements accepted with tests; all tests of the module and of the four tools pass | `go test ./...` and each tool's tests (Go 1.27.5, darwin/arm64) |
