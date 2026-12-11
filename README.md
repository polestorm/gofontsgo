# gofontsgo

Free fonts (SIL Open Font License 1.1) embedded in Go programs, each with its licence, its exact upstream source
and a tested list of the characters it covers, Polish letters included. Ready to use in three places: an HTML
page served by Go (`@font-face`, inline or as cached HTTP resources), a PDF made with `gopdfgo/htmlpdf`, and
any code that wants the bytes of a font. Pure Go, no cgo, no dependencies.

**Status: stage 3 of 3 before v0.1.0 — fonts, coverage check, CSS and PDF helpers and the comparison are in;
the `cmap` parser has passed its fuzzing campaign. Not released.**

| | gofontsgo | `golang.org/x/image/font/gofont` |
|---|---|---|
| faces covering Polish, Latin-1, quotes and dashes, currency signs¹ | 🥈 14 of 15 (Noto Sans Mono lacks U+00AD) | 🥇 12 of 12 |
| choice of typefaces | 🥇 6 families: sans, mono, two narrow widths (15 faces) | 🥈 1 design: Go (12 faces) |
| smallest unit a program imports² | 🥈 a family: 0.27–1.75 MB | 🥇 a face: about 0.16 MB |
| licence text available to the program | 🥇 `Family.License` | 🥈 in the repository only |
| upstream file pinned by commit and SHA-256, re-fetch tool | 🥇 ✓ (`manifest.json`, `tools/fetchfonts`) | n/a: the fonts are made in that repository |
| ready `@font-face` (inline, or HTTP with a year-long cache) | 🥇 ✓ | 🥈 — |
| Polish text checked in a PDF from `gopdfgo/htmlpdf`³ | 🥇 ✓ every face | not measured |
| own `cmap` reader, cross-checked⁴ | 🥇 ✓ same answer on every code point | 🥈 — (bytes only) |
| no cgo; module without dependencies | 🥇 ✓ | 🥈 no cgo; module `golang.org/x/image` requires `x/sys`, `x/text` |

Measured on 2026-12-06 (gofontsgo at the commit that added this table, `golang.org/x/image` v0.48.0); rows without
a footnote come from each package's documentation and `go.mod`. How each row was measured, and how to repeat
it: [docs/methodology.md](docs/methodology.md).
¹ [docs/results/compare.md](docs/results/compare.md), measured with `fonts.Covers` on every file of both.
² [docs/results/size.md](docs/results/size.md): a program grows by the files of the family plus 16–27 KB;
gofont: 1,951,876 bytes in 12 packages, one face each ([docs/results/compare.md](docs/results/compare.md)).
³ [docs/results/pdfcheck.txt](docs/results/pdfcheck.txt): 33 checks with gopdfgo v0.1.1 and Poppler's pdftotext.
⁴ [docs/results/compare.md](docs/results/compare.md): `fonts.Covers` and `golang.org/x/image/font/sfnt` (run as a
black box) agree on all 1,112,064 code points of each of the 15 files.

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

Stage 3 of the [roadmap](docs/roadmap.md) (in Polish). Not released. The `cmap` parser has a fuzzer; its first campaign
(24 core-hours on commit `3957190`, 4 hours of wall-clock time, 4.54 billion executions) found no failures
([test log](docs/test-log.md)).

## The test corpus

The corpus is the embedded font files themselves; each is listed with its pinned upstream address and SHA-256
in `<family>/manifest.json`. `cd tools/fetchfonts && go run . -root ../..` downloads every file again and checks
it against the manifest and against the copy in the repository; `go test ./...` checks the copies, the licences,
the weights and styles against each file's `OS/2` table and the declared character sets against each file's
`cmap`. Unit tests of the parser build small fonts in code, damaged in about thirty ways.

## How the comparison was measured

Three tools, each a separate module in `tools/` with its raw output in [docs/results/](docs/results/):
`tools/compare` (coverage of both candidates and the cross-check of the `cmap` reader), `tools/size` (growth
of a program per package) and `tools/pdfcheck` (PDF from `gopdfgo/htmlpdf`, read back with `pdftotext`). The
commands, versions, settings and what counts as a failure are in [docs/methodology.md](docs/methodology.md).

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
