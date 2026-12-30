# gofontsgo — instructions for Claude Code

Project: free fonts (SIL OFL 1.1) embedded in Go programs, with their licences, tested character coverage
(Polish letters!) and ready use in three places: an HTML page served by Go (`@font-face`), a PDF from
`gopdfgo/htmlpdf` (`[]htmlpdf.Font`) and any code that wants the bytes of a font. Pure Go, no cgo, no
dependencies. Short name: *fonts.

Start with `README.md`, `docs/roadmap.md`, `docs/adr/0001-scope-and-acceptance.md` and `requirements/README.md`.

## State (2026-12-30)

- Stages 0–2 done on 2026-12-06 (ADR 0001–0003): 15 faces in 6 family packages with manifests, own `cmap`
  reader, `fonts.CSS`/`CSSDataURL`/`PDFFonts`, `fonts/fontserver`, tools `fetchfonts`, `pdfcheck`, `size`,
  `compare`. All requirements in `requirements/` are accepted and tested.
- Stage 3: comparison with `gofont` in the README, CMAP-006 and API-003 done; the `FuzzCmap` campaign
  (commit `3957190`, M6, 6 × 4 h = 24 core-hours) passed on 2026-12-07 (`docs/test-log.md`).
- Open questions: none (`docs/adr/open-questions.md`).

## Deviations from the family rules

- **The repository is private** (ADR 0004, owner's decision of 2026-12-06; replaces point 4 of ADR 0002): no
  `gogo` topic and no entry in `polestorm/README.md` until the owner decides otherwise. It still follows the
  rules for public repositories, so making it public needs no rework.

## Consumers

- ksefbridge (`ksefbridge.pro/internal/invoicepdf/fonts/`, the same Noto Sans files; later its GUI with
  Encode Sans in three widths and JetBrains Mono) and xml.pro (`internal/shop/fonts`, `internal/esfpdf/fonts`)
  keep copies of the fonts today. They move to the module in separate tasks in their own repositories, from a
  signed tag only; they are never edited from here.
- **xml.pro is production: do not migrate it.** At most `dev.xml.pro` (owner's decision of 2026-12-30).
- The problem the module catches with a test: Orbitron (the StormHorizon logo font) has no Polish letters, so it
  was dropped. Every family declares the character sets it covers and `TestCoverage` checks them on every file.

## How we work

- Test first, then code. Commit and push only when the owner asks.
- The **family rules** are in the global `~/.claude/CLAUDE.md` and are not repeated here.
- The font files are the payload of the module and **live in the repository** (the OFL allows it), each with its
  origin in `<family>/manifest.json`: address pinned to a commit and SHA-256; `tools/fetchfonts` downloads them
  again and checks the sums. Files stay unchanged: no subsetting, no conversion (otherwise the Reserved Font Name
  clause applies).
- Clean provenance: the `cmap` reader is written from the OpenType specification; implementations we do not read
  are listed in `docs/provenance.md` (they may be run as black boxes, as `tools/compare` does with
  `golang.org/x/image/font/sfnt`).
