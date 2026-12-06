# Methodology

## Measurements of gofontsgo

Each tool is a separate Go module in `tools/`; its raw output is kept in `docs/results/` and dated in
`docs/testing.md` with the commit it was run on.

- **PDF** — `cd tools/pdfcheck && go run . > ../../docs/results/pdfcheck.txt`. Needs `pdftotext` from Poppler
  (Homebrew `poppler`, Debian/Ubuntu `poppler-utils`); the first line of the output records its version and the
  gopdfgo engine version (gopdfgo is pinned in `tools/pdfcheck/go.mod`). For every face of every family it makes
  a PDF with `htmlpdf.Render` and that face alone in `Options.Fonts`, and compares the text from `pdftotext`
  (whitespace collapsed) with the text written; any engine warning fails the check. For every face of Encode
  Sans it measures the width of one long word (`pdftotext -bbox`) in three PDFs: the face alone (reference),
  all Encode Sans files with `font-family: "Encode Sans"` and `font-stretch`, and the rules of
  `fonts.CSSDataURL` with the module's family names; a difference over 0.01 pt fails the check. The engine is
  deterministic, so one run is enough; `go test` in the tool runs the same checks.
- **Size** — `cd tools/size && go run . -root ../.. -o ../../docs/results/size.md`. Builds a program that
  prints one value with `fmt`, and one program per case that also imports the packages named, all with
  `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`; the output records the Go version and platform. Sizes
  are exact bytes of one build; they change with the Go version and platform, not between runs.

## Comparison with other candidates (planned, stage 3)

- **Candidates**: gofontsgo; `golang.org/x/image/font/gofont` (Go fonts, BSD licence); other Go modules that
  embed OFL fonts (to be listed with version and commit before measuring); a hand-made copy of the font files
  with an `@font-face` block in base64 (what our programs do today).
- **Coverage**: our parser cross-checked against a black-box run of another `cmap` reader on every embedded
  file (requirement CMAP-006); the same character sets checked on the other candidates' fonts.
- **Size**: the same `tools/size` method for each candidate.
