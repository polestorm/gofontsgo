// Package encodesans embeds Encode Sans in three widths as static TrueType files by the Encode Project Authors
// (Impallari Type, Andres Torresi, Jacques Le Bailly; static instances by Stephen Nixon), under the SIL Open
// Font License 1.1 with the Reserved Font Name "Encode Sans". The files are unchanged; their pinned sources and
// SHA-256 sums are in manifest.json in this directory.
//
// Inside the files all widths belong to the family "Encode Sans". This package presents each width as a family
// of its own, with the names Google Fonts uses, so that CSS and PDF can choose a width by name.
package encodesans

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed EncodeSans-Light.ttf
	light []byte
	//go:embed EncodeSans-Regular.ttf
	regular []byte
	//go:embed EncodeSans-Medium.ttf
	medium []byte
	//go:embed EncodeSans-SemiBold.ttf
	semiBold []byte
	//go:embed EncodeSans-SemiCondensedRegular.ttf
	semiCondensedRegular []byte
	//go:embed EncodeSans-SemiCondensedMedium.ttf
	semiCondensedMedium []byte
	//go:embed EncodeSans-SemiCondensedSemiBold.ttf
	semiCondensedSemiBold []byte
	//go:embed EncodeSans-CondensedRegular.ttf
	condensedRegular []byte
	//go:embed EncodeSans-CondensedSemiBold.ttf
	condensedSemiBold []byte
	//go:embed OFL.txt
	license string
)

const source = "https://github.com/thundernixon/Encode-Sans@6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc"

var charSets = []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency}

// Family is Encode Sans in the normal width: 300, 400, 500 and 600 upright (about 0.65 MB).
var Family = fonts.Family{
	Name: "Encode Sans",
	Faces: []fonts.Face{
		{Weight: 300, Style: fonts.Normal, FileName: "EncodeSans-Light.ttf", Data: light},
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-Regular.ttf", Data: regular},
		{Weight: 500, Style: fonts.Normal, FileName: "EncodeSans-Medium.ttf", Data: medium},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-SemiBold.ttf", Data: semiBold},
	},
	CharSets: charSets,
	License:  license,
	Source:   source,
}

// SemiCondensed is Encode Sans Semi Condensed: 400, 500 and 600 upright (about 0.5 MB).
var SemiCondensed = fonts.Family{
	Name: "Encode Sans Semi Condensed",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedRegular.ttf", Data: semiCondensedRegular},
		{Weight: 500, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedMedium.ttf", Data: semiCondensedMedium},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-SemiCondensedSemiBold.ttf", Data: semiCondensedSemiBold},
	},
	CharSets: charSets,
	License:  license,
	Source:   source,
}

// Condensed is Encode Sans Condensed: 400 and 600 upright (about 0.3 MB).
var Condensed = fonts.Family{
	Name: "Encode Sans Condensed",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "EncodeSans-CondensedRegular.ttf", Data: condensedRegular},
		{Weight: 600, Style: fonts.Normal, FileName: "EncodeSans-CondensedSemiBold.ttf", Data: condensedSemiBold},
	},
	CharSets: charSets,
	License:  license,
	Source:   source,
}
