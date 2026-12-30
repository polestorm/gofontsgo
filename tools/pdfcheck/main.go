// Command pdfcheck makes PDF files with github.com/polestorm/gopdfgo/htmlpdf and the fonts of this module and
// checks them with pdftotext (Poppler) as a black box:
//
//   - every face of every family: a text with Polish letters, quotation marks, dashes and currency signs comes
//     out of the PDF as the same text, and the engine gives no warning;
//   - the widths of Encode Sans: a width is chosen with font-family "Encode Sans" and font-stretch when the
//     fonts are given in Options.Fonts, and with the module's family names ("Encode Sans Semi Condensed")
//     when the page carries the rules of fonts.CSSDataURL. The word is measured and compared with a PDF made
//     with that one file only.
//
// It is a separate module so that the library keeps no dependencies.
//
//	cd tools/pdfcheck && go run . [-out ../../out/pdfcheck]
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/polestorm/gofontsgo/encodesans"
	"github.com/polestorm/gofontsgo/encodesanscondensed"
	"github.com/polestorm/gofontsgo/encodesanssemicondensed"
	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/jetbrainsmono"
	"github.com/polestorm/gofontsgo/notosans"
	"github.com/polestorm/gofontsgo/notosansmono"
	"github.com/polestorm/gopdfgo/htmlpdf"
)

// sample is the text checked in every face: Polish letters, quotation marks, a dash, an ellipsis, currencies.
const sample = "Zażółć gęślą jaźń. ZAŻÓŁĆ GĘŚLĄ JAŹŃ — „cytat” ‘a’ «b» … 12,50 € 3 £ 4 $ 5 ¥"

// families lists every family with the family name stored in its files (htmlpdf picks them by it from
// Options.Fonts) and the font-stretch that picks the width.
var families = []struct {
	fam     fonts.Family
	inFile  string
	stretch string
}{
	{notosans.Family, "Noto Sans", "normal"},
	{notosansmono.Family, "Noto Sans Mono", "normal"},
	{encodesans.Family, "Encode Sans", "normal"},
	{encodesanssemicondensed.Family, "Encode Sans", "semi-condensed"},
	{encodesanscondensed.Family, "Encode Sans", "condensed"},
	{jetbrainsmono.Family, "JetBrains Mono", "normal"},
}

func main() {
	out := flag.String("out", "", "directory to keep the PDF files in (optional)")
	flag.Parse()
	n, err := run(*out, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pdfcheck:", err)
		os.Exit(1)
	}
	fmt.Printf("pdfcheck: %d checks passed\n", n)
}

// run makes all checks and returns their number; an error when any of them failed.
func run(outDir string, log io.Writer) (int, error) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		return 0, errors.New("pdftotext (Poppler) not found")
	}
	if v, err := exec.Command("pdftotext", "-v").CombinedOutput(); err == nil {
		first, _, _ := strings.Cut(string(v), "\n")
		fmt.Fprintf(log, "# %s; gopdfgo %s %s\n", strings.TrimSpace(first), htmlpdf.EngineName, htmlpdf.EngineVersion)
	}
	r := &runner{outDir: outDir, log: log}

	for _, f := range families {
		for _, face := range f.fam.Faces {
			name := "text " + face.FileName
			html := page(f.inFile, f.stretch, face, "", sample)
			pdf, err := r.render(name, html, fonts.PDFFonts(fonts.Family{Faces: []fonts.Face{face}}))
			if err != nil {
				r.fail(name, err)
				continue
			}
			text, err := pdftotext(pdf, false)
			if err != nil {
				r.fail(name, err)
			} else if got := strings.Join(strings.Fields(text), " "); got != sample {
				r.fail(name, fmt.Errorf("text in the PDF %q, want %q", got, sample))
			} else {
				r.pass(name, "text as written")
			}
		}
	}

	// Widths of Encode Sans: a word in the chosen face is as wide as in a PDF with the right file alone.
	all := fonts.PDFFonts(encodesans.Family, encodesanssemicondensed.Family, encodesanscondensed.Family)
	for _, f := range families[2:5] {
		for _, face := range f.fam.Faces {
			ref, err := r.width("reference "+face.FileName, page(f.inFile, "normal", face, "", word), fonts.PDFFonts(fonts.Family{Faces: []fonts.Face{face}}))
			if err != nil {
				continue
			}
			r.compare("Options.Fonts + font-stretch "+face.FileName, page(f.inFile, f.stretch, face, "", word), all, ref)
			css := fonts.CSSDataURL(encodesans.Family, encodesanssemicondensed.Family, encodesanscondensed.Family)
			r.compare("CSSDataURL + family name "+face.FileName, page(f.fam.Name, "normal", face, css, word), fonts.PDFFonts(notosans.Family), ref)
		}
	}
	if r.failed > 0 {
		return r.passed, fmt.Errorf("%d of %d checks failed", r.failed, r.passed+r.failed)
	}
	return r.passed, nil
}

// word is the word measured when choosing a width: long, so that differences between faces stand out.
const word = "ZażółćgęśląjaźńZAŻÓŁĆGĘŚLĄJAŹŃ"

func page(family, stretch string, face fonts.Face, css, text string) []byte {
	return []byte(fmt.Sprintf(`<!DOCTYPE html><html lang="pl"><head><meta charset="utf-8"><title>pdfcheck</title><style>%s
@page{size:A4 landscape;margin:1cm}
p{font-family:"%s";font-stretch:%s;font-weight:%d;font-style:%s;font-size:12pt;hyphens:none}</style></head>
<body><p>%s</p></body></html>`, css, family, stretch, face.Weight, face.Style, text))
}

type runner struct {
	outDir         string
	log            io.Writer
	passed, failed int
}

func (r *runner) pass(name, detail string) {
	r.passed++
	fmt.Fprintf(r.log, "ok\t%s\t%s\n", name, detail)
}

func (r *runner) fail(name string, err error) {
	r.failed++
	fmt.Fprintf(r.log, "FAIL\t%s\t%v\n", name, err)
}

func (r *runner) render(name string, html []byte, fs []fonts.NamedFont) ([]byte, error) {
	var opts htmlpdf.Options
	for _, f := range fs {
		opts.Fonts = append(opts.Fonts, htmlpdf.Font{Name: f.Name, Data: f.Data})
	}
	res, err := htmlpdf.Render(context.Background(), html, opts)
	if err != nil {
		return nil, err
	}
	if len(res.Warnings) > 0 {
		return nil, fmt.Errorf("engine warnings: %v", res.Warnings)
	}
	if r.outDir != "" {
		os.MkdirAll(r.outDir, 0o755)
		file := regexp.MustCompile(`[^A-Za-z0-9.-]+`).ReplaceAllString(name, "_") + ".pdf"
		os.WriteFile(filepath.Join(r.outDir, file), res.PDF, 0o644)
	}
	return res.PDF, nil
}

func (r *runner) width(name string, html []byte, fs []fonts.NamedFont) (float64, error) {
	pdf, err := r.render(name, html, fs)
	if err == nil {
		var w float64
		if w, err = wordWidth(pdf); err == nil {
			return w, nil
		}
	}
	r.fail(name, err)
	return 0, err
}

func (r *runner) compare(name string, html []byte, fs []fonts.NamedFont, want float64) {
	got, err := r.width(name, html, fs)
	if err != nil {
		return
	}
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		r.fail(name, fmt.Errorf("word width %.2f pt, with the file alone %.2f pt: another face was chosen", got, want))
		return
	}
	r.pass(name, fmt.Sprintf("word width %.2f pt, as with the file alone", got))
}

func pdftotext(pdf []byte, bbox bool) (string, error) {
	args := []string{"-enc", "UTF-8"}
	if bbox {
		args = append(args, "-bbox")
	}
	cmd := exec.Command("pdftotext", append(args, "-", "-")...)
	cmd.Stdin = bytes.NewReader(pdf)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	return string(out), err
}

var wordBox = regexp.MustCompile(`<word xMin="([0-9.]+)" yMin="[0-9.]+" xMax="([0-9.]+)"`)

// wordWidth returns the width of the first word on the page according to pdftotext -bbox, in points.
func wordWidth(pdf []byte) (float64, error) {
	out, err := pdftotext(pdf, true)
	if err != nil {
		return 0, err
	}
	m := wordBox.FindStringSubmatch(out)
	if m == nil {
		return 0, errors.New("no word in the PDF")
	}
	x0, _ := strconv.ParseFloat(m[1], 64)
	x1, _ := strconv.ParseFloat(m[2], 64)
	return x1 - x0, nil
}
