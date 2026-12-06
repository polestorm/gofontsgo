// Package encodesanssemicondensed embeds Encode Sans Semi Condensed as static TrueType files by the Encode Project Authors (Impallari Type,
// Andres Torresi, Jacques Le Bailly; static instances by Stephen Nixon), under the SIL Open Font License 1.1
// with the Reserved Font Name "Encode Sans". The files are unchanged; their pinned sources and SHA-256 sums are
// in manifest.json in this directory.
//
// Inside the files all widths of Encode Sans belong to the family "Encode Sans" and differ by width class.
// In CSS rules made by this module the family is named "Encode Sans Semi Condensed". A PDF engine that takes the fonts as
// files (gopdfgo/htmlpdf with Options.Fonts) uses the name inside the files: there choose this width with
// font-family: "Encode Sans" and font-stretch: semi-condensed (ADR 0003).
package encodesanssemicondensed

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed EncodeSans-SemiCondensedRegular.ttf
	face400 []byte
	//go:embed EncodeSans-SemiCondensedMedium.ttf
	face500 []byte
	//go:embed EncodeSans-SemiCondensedSemiBold.ttf
	face600 []byte
	//go:embed OFL.txt
	license string
)

// Family is Encode Sans Semi Condensed: 400, 500, 600 upright (about 0.49 MB).
var Family = fonts.Family{
	Name: "Encode Sans Semi Condensed",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedRegular.ttf", Data: face400},
		{Weight: 500, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedMedium.ttf", Data: face500},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedSemiBold.ttf", Data: face600},
	},
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/thundernixon/Encode-Sans@6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc",
}
