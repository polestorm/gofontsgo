# Provenance

gofontsgo has two kinds of content with different origins.

## Font files

The font files are third-party works under the SIL Open Font License 1.1. They are redistributed byte for byte:
no subsetting, no conversion, no renaming of fonts (so the Reserved Font Name clause of the OFL is not engaged).
Every file is listed in its family's manifest with the source address, the pinned upstream commit or release
and its SHA-256; `tools/fetchfonts` downloads each file again and checks the sum. The upstream licence file
(`OFL.txt`) is kept next to the fonts of each family.

Sources (ADR 0002; every file is pinned to a full commit in its family's manifest):

| Family | Repository | Commit | Directory |
|---|---|---|---|
| Noto Sans, Noto Sans Mono | `github.com/notofonts/notofonts.github.io` | `bfc31afe577504bc57290a92d067747a4331e3a3` | `fonts/NotoSans/unhinted/ttf/`, `fonts/NotoSansMono/unhinted/ttf/` |
| Encode Sans (normal, Semi Condensed, Condensed) | `github.com/thundernixon/Encode-Sans` | `6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc` | `fonts/EncodeSans/static/` |
| JetBrains Mono | `github.com/JetBrains/JetBrainsMono` | `cd5227bd1f61dff3bbd6c814ceaf7ffd95e947d9` (tag `v2.304`) | `fonts/ttf/` |

## Code

The code is written from public specifications:

- the OpenType specification (Microsoft, `https://learn.microsoft.com/typography/opentype/spec/`): the table
  directory, the `cmap` table (formats 4 and 12), `name`, `OS/2`, `head`;
- Apple TrueType Reference Manual (`https://developer.apple.com/fonts/TrueType-Reference-Manual/`) as a second
  reading of the same tables;
- CSS Fonts Module Level 4 (W3C) for `@font-face`, RFC 2397 for `data:` URLs, RFC 9110/9111 for HTTP caching.

Implementations we do not read or copy (they may be run as black boxes, e.g. to compare coverage results):
`golang.org/x/image/font/sfnt` and `golang.org/x/image/font/opentype`, `github.com/go-text/typesetting`,
FreeType, HarfBuzz, fontTools, opentype.js, `ttf-parser`, and the font code inside our own `gopdfgo`, which is
built on `go-text/typesetting` (checked 2026-12-06).
