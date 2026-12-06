// Package encodesans embeds Encode Sans in the normal width as static TrueType files by the Encode Project Authors (Impallari Type,
// Andres Torresi, Jacques Le Bailly; static instances by Stephen Nixon), under the SIL Open Font License 1.1
// with the Reserved Font Name "Encode Sans". The files are unchanged; their pinned sources and SHA-256 sums are
// in manifest.json in this directory.
//
// Inside the files all widths of Encode Sans belong to the family "Encode Sans" and differ by width class.
// In CSS rules made by this module the family is named "Encode Sans". A PDF engine that takes the fonts as
// files (gopdfgo/htmlpdf with Options.Fonts) uses the name inside the files: there choose this width with
// font-family: "Encode Sans" and font-stretch: normal (ADR 0003).
package encodesans

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed EncodeSans-Light.ttf
	face300 []byte
	//go:embed EncodeSans-Regular.ttf
	face400 []byte
	//go:embed EncodeSans-Medium.ttf
	face500 []byte
	//go:embed EncodeSans-SemiBold.ttf
	face600 []byte
	//go:embed OFL.txt
	license string
)

// Family is Encode Sans: 300, 400, 500, 600 upright (about 0.65 MB).
var Family = fonts.Family{
	Name: "Encode Sans",
	Faces: []fonts.Face{
		{Weight: 300, Style: fonts.Normal, FileName: "EncodeSans-Light.ttf", Data: face300},
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-Regular.ttf", Data: face400},
		{Weight: 500, Style: fonts.Normal, FileName: "EncodeSans-Medium.ttf", Data: face500},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-SemiBold.ttf", Data: face600},
	},
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/thundernixon/Encode-Sans@6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc",
}
