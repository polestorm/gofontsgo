# Comparison

Made by `tools/compare` (`cd tools/compare && go run . -o ../../docs/results/compare.md`); candidate versions: golang.org/x/image v0.48.0; go1.26.6.

## Cross-check of the cmap parser (CMAP-006)

For every code point U+0000–U+10FFFF except surrogates: mapped to a glyph other than 0 by `fonts.Covers` and by `golang.org/x/image/font/sfnt` (`GlyphIndex`).

| File | Code points mapped | Same answer | Different |
|---|---:|---:|---:|
| NotoSans-Regular.ttf | 2965 | 1112064 | 0 |
| NotoSans-Italic.ttf | 2962 | 1112064 | 0 |
| NotoSans-Bold.ttf | 2965 | 1112064 | 0 |
| NotoSans-BoldItalic.ttf | 2962 | 1112064 | 0 |
| NotoSansMono-Regular.ttf | 3490 | 1112064 | 0 |
| EncodeSans-Light.ttf | 687 | 1112064 | 0 |
| EncodeSans-Regular.ttf | 687 | 1112064 | 0 |
| EncodeSans-Medium.ttf | 687 | 1112064 | 0 |
| EncodeSans-SemiBold.ttf | 687 | 1112064 | 0 |
| EncodeSans-SemiCondensedRegular.ttf | 687 | 1112064 | 0 |
| EncodeSans-SemiCondensedMedium.ttf | 687 | 1112064 | 0 |
| EncodeSans-SemiCondensedSemiBold.ttf | 687 | 1112064 | 0 |
| EncodeSans-CondensedRegular.ttf | 687 | 1112064 | 0 |
| EncodeSans-CondensedSemiBold.ttf | 687 | 1112064 | 0 |
| JetBrainsMono-Regular.ttf | 1363 | 1112064 | 0 |

## Character coverage

Faces of each family that map every character of the set (measured with `fonts.Covers`).

| Family | Faces | Bytes embedded | Polish | Latin1 | Punctuation | Currency |
|---|---:|---:|---|---|---|---|
| Noto Sans | 4 | 1752556 | 4/4 | 4/4 | 4/4 | 4/4 |
| Noto Sans Mono | 1 | 388660 | 1/1 | 0/1 | 1/1 | 1/1 |
| Encode Sans | 4 | 646620 | 4/4 | 4/4 | 4/4 | 4/4 |
| Encode Sans Semi Condensed | 3 | 487632 | 3/3 | 3/3 | 3/3 | 3/3 |
| Encode Sans Condensed | 2 | 325972 | 2/2 | 2/2 | 2/2 | 2/2 |
| JetBrains Mono | 1 | 273900 | 1/1 | 1/1 | 1/1 | 1/1 |
| Go fonts (gofont) | 12 | 1951876 | 12/12 | 12/12 | 12/12 | 12/12 |
