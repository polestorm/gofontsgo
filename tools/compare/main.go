// Command compare measures what the README compares:
//
//   - cross-check of the cmap parser of package fonts (CMAP-006): for every embedded file and every Unicode code
//     point, "mapped to a glyph" according to fonts.Covers and according to golang.org/x/image/font/sfnt, run as
//     a black box (its code is not read, see docs/provenance.md);
//   - character coverage of every face of gofontsgo and of golang.org/x/image/font/gofont (Go fonts) for the
//     sets Polish, Latin1, Punctuation and Currency, measured with fonts.Covers on the candidates' files;
//   - bytes a program embeds per family.
//
// It is a separate module so that the library keeps no dependencies.
//
//	cd tools/compare && go run . -o ../../docs/results/compare.md
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/gofont/gosmallcapsitalic"
	"golang.org/x/image/font/sfnt"

	"github.com/polestorm/gofontsgo/encodesans"
	"github.com/polestorm/gofontsgo/encodesanscondensed"
	"github.com/polestorm/gofontsgo/encodesanssemicondensed"
	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/jetbrainsmono"
	"github.com/polestorm/gofontsgo/notosans"
	"github.com/polestorm/gofontsgo/notosansmono"
)

var ours = []fonts.Family{
	notosans.Family, notosansmono.Family, encodesans.Family, encodesanssemicondensed.Family,
	encodesanscondensed.Family, jetbrainsmono.Family,
}

// goFonts holds the Go fonts as one family, one face per x/image package (weights and styles do not matter here).
var goFonts = fonts.Family{Name: "Go fonts (gofont)", Faces: []fonts.Face{
	{FileName: "Go-Regular.ttf", Data: goregular.TTF},
	{FileName: "Go-Italic.ttf", Data: goitalic.TTF},
	{FileName: "Go-Medium.ttf", Data: gomedium.TTF},
	{FileName: "Go-Medium-Italic.ttf", Data: gomediumitalic.TTF},
	{FileName: "Go-Bold.ttf", Data: gobold.TTF},
	{FileName: "Go-Bold-Italic.ttf", Data: gobolditalic.TTF},
	{FileName: "Go-Mono.ttf", Data: gomono.TTF},
	{FileName: "Go-Mono-Italic.ttf", Data: gomonoitalic.TTF},
	{FileName: "Go-Mono-Bold.ttf", Data: gomonobold.TTF},
	{FileName: "Go-Mono-Bold-Italic.ttf", Data: gomonobolditalic.TTF},
	{FileName: "Go-Smallcaps.ttf", Data: gosmallcaps.TTF},
	{FileName: "Go-Smallcaps-Italic.ttf", Data: gosmallcapsitalic.TTF},
}}

var sets = []fonts.CharSet{fonts.Polish, fonts.Latin1, fonts.Punctuation, fonts.Currency}

func main() {
	out := flag.String("o", "", "write the Markdown result to this file (default: standard output)")
	flag.Parse()
	w := io.Writer(os.Stdout)
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "compare:", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}
	if err := run(w); err != nil {
		fmt.Fprintln(os.Stderr, "compare:", err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	fmt.Fprintf(w, "# Comparison\n\nMade by `tools/compare` (`cd tools/compare && go run . -o ../../docs/results/compare.md`); candidate versions: %s.\n\n", versions())

	fmt.Fprintln(w, "## Cross-check of the cmap parser (CMAP-006)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "For every code point U+0000–U+10FFFF except surrogates: mapped to a glyph other than 0 by `fonts.Covers` and by `golang.org/x/image/font/sfnt` (`GlyphIndex`).")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "| File | Code points mapped | Same answer | Different |")
	fmt.Fprintln(w, "|---|---:|---:|---:|")
	var diffs int
	for _, fam := range ours {
		for _, face := range fam.Faces {
			mapped, same, diff, err := crossCheck(face)
			if err != nil {
				return fmt.Errorf("%s: %v", face.FileName, err)
			}
			diffs += diff
			fmt.Fprintf(w, "| %s | %d | %d | %d |\n", face.FileName, mapped, same, diff)
		}
	}

	fmt.Fprintln(w, "\n## Character coverage")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Faces of each family that map every character of the set (measured with `fonts.Covers`).")
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "| Family | Faces | Bytes embedded |")
	for _, s := range sets {
		fmt.Fprintf(w, " %s |", s.Name)
	}
	fmt.Fprintf(w, "\n|---|---:|---:|%s\n", strings.Repeat("---|", len(sets)))
	for _, fam := range append(append([]fonts.Family{}, ours...), goFonts) {
		var size int
		for _, f := range fam.Faces {
			size += len(f.Data)
		}
		fmt.Fprintf(w, "| %s | %d | %d |", fam.Name, len(fam.Faces), size)
		for _, s := range sets {
			n := 0
			for _, f := range fam.Faces {
				missing, err := fonts.Covers(f, s.Runes())
				if err != nil {
					return fmt.Errorf("%s: %v", f.FileName, err)
				}
				if len(missing) == 0 {
					n++
				}
			}
			fmt.Fprintf(w, " %d/%d |", n, len(fam.Faces))
		}
		fmt.Fprintln(w)
	}
	if diffs > 0 {
		return fmt.Errorf("the cmap parser and x/image/font/sfnt disagree on %d code points", diffs)
	}
	return nil
}

// crossCheck compares, for every code point, the answer of fonts.Covers with GlyphIndex of x/image/font/sfnt.
func crossCheck(face fonts.Face) (mapped, same, diff int, err error) {
	f, err := sfnt.Parse(face.Data)
	if err != nil {
		return 0, 0, 0, err
	}
	var all []rune
	for r := rune(0); r <= 0x10FFFF; r++ {
		if r < 0xD800 || r > 0xDFFF {
			all = append(all, r)
		}
	}
	missing, err := fonts.Covers(face, all)
	if err != nil {
		return 0, 0, 0, err
	}
	notMapped := make(map[rune]bool, len(missing))
	for _, r := range missing {
		notMapped[r] = true
	}
	var buf sfnt.Buffer
	for _, r := range all {
		g, err := f.GlyphIndex(&buf, r)
		if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
			return 0, 0, 0, err
		}
		theirs, ours := g != 0, !notMapped[r]
		if ours {
			mapped++
		}
		if theirs == ours {
			same++
		} else {
			diff++
		}
	}
	return mapped, same, diff, nil
}

func versions() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	var v []string
	for _, d := range bi.Deps {
		if d.Path == "golang.org/x/image" {
			v = append(v, d.Path+" "+d.Version)
		}
	}
	return strings.Join(v, ", ") + "; " + bi.GoVersion
}
