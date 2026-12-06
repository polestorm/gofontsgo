// Package jetbrainsmono embeds JetBrains Mono Regular, version 2.304, a static TrueType file by the JetBrains
// Mono Project Authors, under the SIL Open Font License 1.1. The file is unchanged; its pinned source and
// SHA-256 sum are in manifest.json in this directory.
package jetbrainsmono

import (
	_ "embed"

	"github.com/polestorm/gofontsgo/fonts"
)

var (
	//go:embed JetBrainsMono-Regular.ttf
	regular []byte
	//go:embed OFL.txt
	license string
)

// Family is JetBrains Mono: 400 upright (about 0.3 MB).
var Family = fonts.Family{
	Name: "JetBrains Mono",
	Faces: []fonts.Face{
		{Weight: 400, Style: fonts.Normal, FileName: "JetBrainsMono-Regular.ttf", Data: regular},
	},
	CharSets: []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency},
	License:  license,
	Source:   "https://github.com/JetBrains/JetBrainsMono@cd5227bd1f61dff3bbd6c814ceaf7ffd95e947d9",
}
