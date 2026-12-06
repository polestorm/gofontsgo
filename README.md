# gofontsgo

Free fonts (SIL Open Font License 1.1) embedded in Go programs, each with its licence, its exact upstream source
and a tested list of the characters it covers, Polish letters included. Ready to use in three places: an HTML
page served by Go (`@font-face`, inline or as cached HTTP resources), a PDF made with `gopdfgo/htmlpdf`, and
any code that wants the bytes of a font. Pure Go, no cgo, no dependencies.

**Status: stage 1 — the fonts, their manifests and the coverage check are in; the CSS and PDF helpers come in
stage 2. Not released.**

| | gofontsgo | `golang.org/x/image/font/gofont` | hand-made copy + base64 `@font-face` |
|---|---|---|---|
| licence text and source pinned per file | ✓ (K1, K6) | not measured | not measured |
| tested character coverage per face | ✓ (K2) | not measured | not measured |
| ready `@font-face` (inline and HTTP with cache) | planned | not measured | not measured |
| ready font list for `gopdfgo/htmlpdf` | planned | not measured | not measured |
| binary grows only by the families imported | by design (K5); size not measured yet | not measured | not measured |
| no cgo, no dependencies | ✓ | not measured | not measured |

A ✓ in the gofontsgo column stands for a requirement with a test (`requirements/`), not for a comparison.
Nothing has been measured against the other candidates yet, so no medals are awarded; the planned candidates
and measurements are in [docs/methodology.md](docs/methodology.md).

## Why gofontsgo

Programs that print PDF in pure Go, or serve pages from a local server without internet access and with a
`default-src 'self'` content security policy, need fonts inside the binary. Copying TTF files and writing
`@font-face` by hand in every program multiplies copies whose origin nobody remembers, and nothing tells you
that a font lacks Polish letters until a customer sees a missing glyph. gofontsgo keeps each font once, with
its licence and checksum, and a test that fails when a face does not cover the characters it promises.

It is weaker where you need fonts it does not ship: it only carries a short list of OFL families, only static
TTF/OTF files (no variable fonts, no WOFF2), and it does no subsetting, shaping or rendering. Each family is
whole files, so even one weight of Noto Sans adds about 0.43 MB to a program. Noto Sans Mono lacks U+00AD
SOFT HYPHEN, so it does not claim full Latin-1.

## Contents

- `fonts` — types `Family`, `Face`, `Style`, `CharSet`, `Error`; `Covers` (characters a face lacks, from its
  own `cmap` table, formats 4 and 12); character sets `Polish`, `Latin1`, `Punctuation`, `Currency`. Holds no
  font data. Planned for stage 2: `CSSDataURL`, `Handler`, `CSSURL`, `PDFFonts`.
- one package per family, each with its own `//go:embed`, files unchanged from upstream:

| Package | Family | Faces | Size | Covers |
|---|---|---|---|---|
| `notosans` | Noto Sans 2.015 | 400, 400 italic, 700, 700 italic | 1.7 MB | Polish, Latin1, Punctuation, Currency |
| `notosansmono` | Noto Sans Mono 2.014 | 400 | 0.39 MB | Polish, Punctuation, Currency |
| `encodesans` | `Family`: Encode Sans | 300, 400, 500, 600 | 0.65 MB | Polish, Latin1, Punctuation, Currency |
| | `SemiCondensed`: Encode Sans Semi Condensed | 400, 500, 600 | 0.49 MB | the same |
| | `Condensed`: Encode Sans Condensed | 400, 600 | 0.33 MB | the same |
| `jetbrainsmono` | JetBrains Mono 2.304 | 400 | 0.27 MB | Polish, Latin1, Punctuation, Currency |

## Usage

```go
import (
	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/notosans"
)

// Is every character of a text in the font?
missing, err := fonts.Covers(notosans.Family.Faces[0], []rune("Zażółć gęślą jaźń — 12,50 €"))

// Fonts for gopdfgo/htmlpdf (a helper comes in stage 2):
var pdfFonts []htmlpdf.Font
for _, f := range notosans.Family.Faces {
	pdfFonts = append(pdfFonts, htmlpdf.Font{Name: f.FileName, Data: f.Data})
}
```

## Status

Stage 1 of the [roadmap](docs/roadmap.md) (in Polish). Not released. The `cmap` parser has a fuzzer; no
fuzzing campaign yet, only a one-minute check ([test log](docs/test-log.md)).

## The test corpus

The corpus is the embedded font files themselves; each is listed with its pinned upstream address and SHA-256
in `<family>/manifest.json`. `cd tools/fetchfonts && go run . -root ../..` downloads every file again and checks
it against the manifest and against the copy in the repository; `go test ./...` checks the copies, the licences,
the weights and styles against each file's `OS/2` table and the declared character sets against each file's
`cmap`.

## How the comparison was measured

It has not been measured yet; see [docs/methodology.md](docs/methodology.md).

## Documentation

- [docs/provenance.md](docs/provenance.md) — where the fonts and the code come from
- [docs/errors.md](docs/errors.md) — error codes
- [docs/test-log.md](docs/test-log.md) — tests and fuzzing per release
- [docs/CHANGELOG.md](docs/CHANGELOG.md)
- `docs/adr/`, `docs/roadmap.md`, `docs/testing.md`, `requirements/` — design records and measurements (Polish)

## License

The Go code and documentation: Apache License 2.0 ([LICENSE](LICENSE), [NOTICE](NOTICE)). The font files: SIL
Open Font License 1.1, unchanged; the licence and copyright of each family are kept next to its files.
