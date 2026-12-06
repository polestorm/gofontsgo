// Package encodesanscondensed embeds Encode Sans Condensed as static TrueType files by the Encode Project Authors (Impallari Type,
// Andres Torresi, Jacques Le Bailly; static instances by Stephen Nixon), under the SIL Open Font License 1.1
// with the Reserved Font Name "Encode Sans". The files are unchanged; their pinned sources and SHA-256 sums are
// in manifest.json in this directory.
//
// Inside the files all widths of Encode Sans belong to the family "Encode Sans" and differ by width class.
// In CSS rules made by this module the family is named "Encode Sans Condensed". A PDF engine that takes the fonts as
// files (gopdfgo/htmlpdf with Options.Fonts) uses the name inside the files: there choose this width with
// font-family: "Encode Sans" and font-stretch: condensed (ADR 0003).
package encodesanscondensed

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed EncodeSans-CondensedRegular.ttf
	face400 []byte
	//go:embed EncodeSans-CondensedSemiBold.ttf
	face600 []byte
	//go:embed OFL.txt
	license string
)

// Family is Encode Sans Condensed: 400, 600 upright (about 0.33 MB).
var Family = fonts.Family{
	Name: "Encode Sans Condensed",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-CondensedRegular.ttf", Data: face400},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-CondensedSemiBold.ttf", Data: face600},
	},
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/thundernixon/Encode-Sans@6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc",
}
