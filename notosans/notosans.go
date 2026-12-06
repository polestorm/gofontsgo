// Package notosans embeds Noto Sans (Regular, Italic, Bold, Bold Italic), version 2.015, unhinted static
// TrueType files by the Noto Project Authors, under the SIL Open Font License 1.1. The files are unchanged;
// their pinned sources and SHA-256 sums are in manifest.json in this directory.
package notosans

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed NotoSans-Regular.ttf
	regular []byte
	//go:embed NotoSans-Italic.ttf
	italic []byte
	//go:embed NotoSans-Bold.ttf
	bold []byte
	//go:embed NotoSans-BoldItalic.ttf
	boldItalic []byte
	//go:embed OFL.txt
	license string
)

// Family is Noto Sans: 400 and 700, upright and italic (about 1.7 MB).
var Family = fonts.Family{
	Name: "Noto Sans",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "NotoSans-Regular.ttf", Data: regular},
		{Weight: 400, Style: fonts.Italic, FileName: "NotoSans-Italic.ttf", Data: italic},
		{Weight: 700, Style: fonts.Normal, FileName: "NotoSans-Bold.ttf", Data: bold},
		{Weight: 700, Style: fonts.Italic, FileName: "NotoSans-BoldItalic.ttf", Data: boldItalic},
	},
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/notofonts/notofonts.github.io@bfc31afe577504bc57290a92d067747a4331e3a3",
}
