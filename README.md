# gofontsgo

Free fonts (SIL Open Font License 1.1) embedded in Go programs, each with its licence, its exact upstream source
and a tested list of the characters it covers, Polish letters included. Ready to use in three places: an HTML
page served by Go (`@font-face`, inline or as cached HTTP resources), a PDF made with `gopdfgo/htmlpdf`, and
any code that wants the bytes of a font. Pure Go, no cgo, no dependencies.

**Status: stage 2 of 3 before v0.1.0 — fonts, coverage check, CSS and PDF helpers are in; the fuzzing campaign
and the comparison measurements come in stage 3. Not released.**

| | gofontsgo | `golang.org/x/image/font/gofont` | hand-made copy + base64 `@font-face` |
|---|---|---|---|
| licence text and source pinned per file | ✓ (K1, K6) | not measured | not measured |
| tested character coverage per face | ✓ (K2) | not measured | not measured |
| ready `@font-face` (inline and HTTP with cache) | ✓ | not measured | not measured |
| fonts for `gopdfgo/htmlpdf`, Polish text checked in the PDF | ✓ (K4)¹ | not measured | not measured |
| a program grows only by the families it imports | ✓ (K5)² | not measured | not measured |
| no cgo, no dependencies | ✓ | not measured | not measured |

A ✓ in the gofontsgo column stands for a requirement with a test (`requirements/`), not for a comparison.
Nothing has been measured against the other candidates yet, so no medals are awarded; the planned candidates
and measurements are in [docs/methodology.md](docs/methodology.md).
¹ [docs/results/pdfcheck.txt](docs/results/pdfcheck.txt): 33 checks with gopdfgo v0.1.1 and Poppler's pdftotext.
² [docs/results/size.md](docs/results/size.md): the files of the family plus 16–27 KB.

## Why gofontsgo

Programs that print PDF in pure Go, or serve pages from a local server without internet access and with a
`default-src 'self'` content security policy, need fonts inside the binary. Copying TTF files and writing
`@font-face` by hand in every program multiplies copies whose origin nobody remembers, and nothing tells you
that a font lacks Polish letters until a customer sees a missing glyph. gofontsgo keeps each font once, with
its licence and checksum, and a test that fails when a face does not cover the characters it promises.

It is weaker where you need fonts it does not ship: it only carries a short list of OFL families, only static
TTF/OTF files (no variable fonts, no WOFF2), and it does no subsetting, shaping or rendering. Each family is
whole files, so even one weight of Noto Sans adds about 0.43 MB to a program. Noto Sans Mono lacks U+00AD
SOFT HYPHEN, so it does not claim full Latin-1. Serving fonts over HTTP (`fonts/fontserver`) brings in
`net/http`, about 1.75 MB, if the program does not have it already.

## Contents

- `fonts` — types `Family`, `Face`, `Style`, `CharSet`, `Error`; `Covers` (characters a face lacks, from its own
  `cmap` table, formats 4 and 12); character sets `Polish`, `Latin1`, `Punctuation`, `Currency`; `CSS`,
  `CSSDataURL` (`@font-face` rules), `PDFFonts` (files for a PDF engine). Holds no font data, no `net/http`.
- `fonts/fontserver` — `Handler` (fonts over HTTP under names with a content hash, cached for a year) and `CSS`
  with the matching URLs.
- one package per family, each with its own `//go:embed`, files unchanged from upstream:

| Package | `Family` | Faces | Size | Covers |
|---|---|---|---|---|
| `notosans` | Noto Sans 2.015 | 400, 400 italic, 700, 700 italic | 1.76 MB | Polish, Latin1, Punctuation, Currency |
| `notosansmono` | Noto Sans Mono 2.014 | 400 | 0.39 MB | Polish, Punctuation, Currency |
| `encodesans` | Encode Sans | 300, 400, 500, 600 | 0.65 MB | Polish, Latin1, Punctuation, Currency |
| `encodesanssemicondensed` | Encode Sans Semi Condensed | 400, 500, 600 | 0.49 MB | the same |
| `encodesanscondensed` | Encode Sans Condensed | 400, 600 | 0.33 MB | the same |
| `jetbrainsmono` | JetBrains Mono 2.304 | 400 | 0.28 MB | Polish, Latin1, Punctuation, Currency |

## Usage

```go
import (
	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/fonts/fontserver"
	"github.com/polestorm/gofontsgo/notosans"
)

// A page served by the program: fonts as cached files, CSS pointing at them.
mux.Handle("/fonts/", http.StripPrefix("/fonts/", fontserver.Handler(notosans.Family)))
css := fontserver.CSS("/fonts/", notosans.Family) // into <style>, then font-family: "Noto Sans"

// A stand-alone page (or one converted to PDF): fonts inside the CSS.
css = fonts.CSSDataURL(notosans.Family)

// PDF with gopdfgo/htmlpdf: fonts as files.
for _, f := range fonts.PDFFonts(notosans.Family) {
	opts.Fonts = append(opts.Fonts, htmlpdf.Font{Name: f.Name, Data: f.Data})
}

// Is every character of a text in the font?
missing, err := fonts.Covers(notosans.Family.Faces[0], []rune("Zażółć gęślą jaźń — 12,50 €"))
```

The narrow widths of Encode Sans are files whose family name is "Encode Sans". With the CSS of this module
(`CSS`, `CSSDataURL`, `fontserver.CSS`) use the names in the table, e.g. `font-family: "Encode Sans Semi
Condensed"`. When a PDF engine gets the files themselves (`PDFFonts`), use `font-family: "Encode Sans"` with
`font-stretch: semi-condensed` or `condensed`. Both ways are checked with `gopdfgo/htmlpdf` by `tools/pdfcheck`.

## Status

Stage 2 of the [roadmap](docs/roadmap.md) (in Polish). Not released. The `cmap` parser has a fuzzer; no fuzzing
campaign yet, only a one-minute check ([test log](docs/test-log.md)).

## The test corpus

The corpus is the embedded font files themselves; each is listed with its pinned upstream address and SHA-256
in `<family>/manifest.json`. `cd tools/fetchfonts && go run . -root ../..` downloads every file again and checks
it against the manifest and against the copy in the repository; `go test ./...` checks the copies, the licences,
the weights and styles against each file's `OS/2` table and the declared character sets against each file's
`cmap`. Unit tests of the parser build small fonts in code, damaged in about thirty ways.

## How the comparison was measured

The comparison with other candidates has not been measured yet. The numbers for gofontsgo itself come from
`tools/pdfcheck` and `tools/size`; how to run them is in [docs/methodology.md](docs/methodology.md).

## Documentation

- [docs/provenance.md](docs/provenance.md) — where the fonts and the code come from
- [docs/errors.md](docs/errors.md) — error codes
- [docs/methodology.md](docs/methodology.md) and [docs/results/](docs/results/) — measurements and raw output
- [docs/test-log.md](docs/test-log.md) — tests and fuzzing per release
- [docs/CHANGELOG.md](docs/CHANGELOG.md)
- `docs/adr/`, `docs/roadmap.md`, `docs/testing.md`, `requirements/` — design records and measurements (Polish)

## License

The Go code and documentation: Apache License 2.0 ([LICENSE](LICENSE), [NOTICE](NOTICE)). The font files: SIL
Open Font License 1.1, unchanged; the licence and copyright of each family are kept next to its files.
