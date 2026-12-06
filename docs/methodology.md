# Methodology

No measurement has been made yet; the comparison table in the README shows only what will be compared.

Planned for stage 3 (before v0.1.0), each with its tool in `tools/` and its raw output in `docs/results/`:

- **Candidates**: gofontsgo; `golang.org/x/image/font/gofont` (Go fonts, BSD licence); other Go modules that
  embed OFL fonts (to be listed with version and commit before measuring); a hand-made copy of the font files
  with an `@font-face` block in base64 (what our programs do today).
- **Coverage**: for each embedded face, the set of characters it maps (`cmap`), checked against named sets
  (Polish letters, Latin-1, typographic quotes and dashes, currency signs). Our own parser is cross-checked
  against a black-box run of another reader; the tool and its version are recorded.
- **Size**: growth of a minimal Go binary that imports one family, built with `-trimpath -ldflags="-s -w"`,
  `CGO_ENABLED=0`, Go version and platform recorded (`tools/size`).
- **Use in PDF**: a PDF made by `gopdfgo/htmlpdf` with a font from the module contains the Polish letters as
  text (`tools/pdfcheck`, a separate module so the library keeps no dependencies).
