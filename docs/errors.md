# Error codes

Every error of the module is a `*fonts.Error` with a stable `Code`; the message is English text for people and
may change. `errors.Is(err, &fonts.Error{Code: "CMAP_FORMAT"})` matches by code. A test checks that this table
and the codes in the package are the same set.

| Code | Meaning | Caller's usual reaction |
|---|---|---|
| `SFNT_HEADER` | not a TrueType/OpenType file (WOFF, WOFF2 and font collections included), or a table directory that does not fit the file | reject the file |
| `SFNT_TABLE` | a needed table (`cmap`, `maxp`, `OS/2`) is missing or too short, or a table appears twice, overlaps another or lies outside the file | reject the file |
| `CMAP_MISSING` | no Unicode `cmap` subtable: none of (3,10), (0,4), (3,1), (0,3) | reject the file |
| `CMAP_FORMAT` | the Unicode subtables have formats other than 4 and 12 | reject the file |
| `CMAP_CORRUPT` | lengths, segments or groups of the subtable are inconsistent, or it maps a character to a glyph beyond `maxp.numGlyphs` | reject the file |
