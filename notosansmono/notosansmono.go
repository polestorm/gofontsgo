// Package notosansmono embeds Noto Sans Mono Regular, version 2.014, an unhinted static TrueType file by the
// Noto Project Authors, under the SIL Open Font License 1.1. The file is unchanged; its pinned source and
// SHA-256 sum are in manifest.json in this directory.
package notosansmono

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed NotoSansMono-Regular.ttf
	regular []byte
	//go:embed OFL.txt
	license string
)

// Family is Noto Sans Mono: 400 upright (about 0.4 MB).
var Family = fonts.Family{
	Name: "Noto Sans Mono",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "NotoSansMono-Regular.ttf", Data: regular},
	},
	// Latin1 is not declared: the font has no glyph for U+00AD SOFT HYPHEN (checked 2026-12-06).
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/notofonts/notofonts.github.io@bfc31afe577504bc57290a92d067747a4331e3a3",
}
