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

## Comparison with other candidates

`cd tools/compare && go run . -o ../../docs/results/compare.md` (needs network once, to download
`golang.org/x/image` at the version pinned in `tools/compare/go.mod`; the output records it and the Go version).

- **Candidates**: gofontsgo; `golang.org/x/image/font/gofont` (Go fonts, BSD licence), all 12 packages. A
  hand-made copy of font files with a base64 `@font-face` block (what our programs did before) is not a package
  and is not measured. Other Go modules that embed OFL fonts are not measured yet.
- **Coverage**: for each face, `fonts.Covers` with the sets Polish, Latin1, Punctuation and Currency; a face
  counts when it maps every character of the set to a glyph other than 0. The candidates' files are read by our
  own parser; it is cross-checked below.
- **Cross-check of the parser** (requirement CMAP-006): for each of our files and each code point
  U+0000–U+10FFFF except surrogates (1,112,064), "mapped" according to `fonts.Covers` and according to
  `golang.org/x/image/font/sfnt` (`Font.GlyphIndex` other than 0). That package is run as a black box; its code
  is not read (`docs/provenance.md`). Any difference fails the tool and its test.
- **Smallest unit**: the bytes of the files embedded by one package (`tools/compare`, column "Bytes embedded",
  and `tools/size`); gofont has one package per face.
- One run is enough: all three measurements are deterministic (no timing).
- Rows of the README table without a footnote (licence text, pinned sources, `@font-face`, dependencies) come
  from the packages' documentation (`go doc`) and `go.mod` files at the versions above.
