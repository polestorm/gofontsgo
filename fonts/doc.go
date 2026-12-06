// Package fonts holds the types and operations shared by the font families of this module. It embeds no font
// data: each family lives in its own package (notosans, notosansmono, encodesans, jetbrainsmono), so a program
// carries only the families it imports.
//
// A Family is a set of faces under one name, with the text of its licence (SIL Open Font License 1.1) and the
// address of its upstream source. Covers reports which characters a face lacks, using the font's own cmap
// table; the character sets Polish, Latin1, Punctuation and Currency are ready-made lists for it. CSS and
// CSSDataURL write @font-face rules, PDFFonts lists the files for a PDF engine such as gopdfgo/htmlpdf. To
// serve the fonts over HTTP use package fontserver; this package does not import net/http.
//
// Errors are *Error values with a stable Code; see docs/errors.md.
package fonts
