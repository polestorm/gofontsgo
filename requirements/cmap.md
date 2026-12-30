# Requirements: the cmap table and character coverage

Status: accepted

| Id | Requirement |
|---|---|
| CMAP-001 | The parser reads the sfnt table directory (TrueType `0x00010000`, `true`, OpenType `OTTO`) and picks a Unicode subtable: (3,10) or (0,4) in format 12, otherwise (3,1) or (0,3) in format 4; other sfnt versions are `SFNT_HEADER`, none of these pairs is `CMAP_MISSING`, the pairs only in other formats are `CMAP_FORMAT`. |
| CMAP-002 | Format 4: segments, `idDelta` (modulo 65536), `idRangeOffset` (addressed from the field), the last segment ends at U+FFFF; format 12: sequential groups. A character is covered when it leads to a glyph other than 0. Every glyph index is checked against `maxp.numGlyphs` when the table is read, so a lookup never goes outside the data. Files with both subtables are read from format 12 (without comparing it with format 4). |
| CMAP-003 | A hostile file (truncated, overlapping or repeated tables, lengths outside the file, segments and groups not increasing, glyph indexes beyond `maxp`) ends with an error with a stable code from `docs/errors.md`, without a panic; the work is bounded by the file size and the number of BMP characters (65,536). Tests: `TestHostileFiles`, `FuzzCmap`; a fuzzing campaign of at least 24 core-hours before v0.1.0 (K3, stage 3). |
| CMAP-004 | `Covers(face, runes)` returns the characters not covered, in the order given, each once; the sets `Polish` (ĄĆĘŁŃÓŚŹŻ ąćęłńóśźż), `Latin1` (U+0020–U+007E, U+00A0–U+00FF), `Punctuation` („ ” “ ‚ ‘ ’ « » – — …) and `Currency` ($ £ ¥ €) are exported as `CharSet` with immutable text (`Runes` returns a copy). |
| CMAP-005 | Every family declares the sets it covers (`Family.CharSets`), at least `Polish`; Noto Sans and Encode Sans also `Punctuation` and `Currency`; `TestCoverage` checks the declaration on every file of the family (K2). |
| CMAP-006 | The parser's result agrees with a black box (another `cmap` reader, run in a tool outside the module) on every embedded file: the same character → glyph map. |
