package fonts

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// NamedFont is one font file in the shape of htmlpdf.Font from github.com/polestorm/gopdfgo/htmlpdf, without
// depending on that module: Name is the file name (the engine uses it in messages), Data the file.
type NamedFont struct {
	Name string
	Data []byte
}

// PDFFonts returns every face of the families as a list for a PDF engine, in the order given. With gopdfgo:
//
//	for _, f := range fonts.PDFFonts(notosans.Family) {
//		opts.Fonts = append(opts.Fonts, htmlpdf.Font{Name: f.Name, Data: f.Data})
//	}
func PDFFonts(families ...Family) []NamedFont {
	var out []NamedFont
	for _, fam := range families {
		for _, face := range fam.Faces {
			out = append(out, NamedFont{Name: face.FileName, Data: face.Data})
		}
	}
	return out
}

// CSSDataURL returns @font-face rules for every face of the families, with the font inside the rule as a
// data: URL, so a page needs nothing else to show the fonts (for example a page converted to PDF, or a
// stand-alone HTML file). The output is the same for the same input. The fonts make the CSS large: base64
// adds a third to the size of the files. To serve the fonts as separate files use package fontserver.
func CSSDataURL(families ...Family) string {
	return CSS(func(face Face) string {
		mime, _ := fileType(face.Data)
		return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(face.Data)
	}, families...)
}

// CSS returns @font-face rules for every face of the families (font-family, font-style, font-weight,
// font-display: swap and src with format()), in the order given, one rule per line. url gives the address of
// each face; CSS quotes it. The output is the same for the same input.
func CSS(url func(Face) string, families ...Family) string {
	var b strings.Builder
	for _, fam := range families {
		for _, face := range fam.Faces {
			_, format := fileType(face.Data)
			b.WriteString("@font-face{font-family:")
			b.WriteString(cssString(fam.Name))
			b.WriteString(";font-style:")
			b.WriteString(face.Style.String())
			b.WriteString(";font-weight:")
			b.WriteString(strconv.Itoa(face.Weight))
			b.WriteString(";font-display:swap;src:url(")
			b.WriteString(cssString(url(face)))
			b.WriteString(") format(\"")
			b.WriteString(format)
			b.WriteString("\");}\n")
		}
	}
	return b.String()
}

// FileType returns the media type (RFC 8081) and the CSS format() keyword of a font file: "font/otf" and
// "opentype" for OpenType with CFF outlines, "font/ttf" and "truetype" otherwise.
func FileType(data []byte) (mime, format string) { return fileType(data) }

func fileType(data []byte) (mime, format string) {
	if len(data) >= 4 && string(data[:4]) == "OTTO" {
		return "font/otf", "opentype"
	}
	return "font/ttf", "truetype"
}

// cssString zapisuje tekst jako łańcuch CSS w cudzysłowie; cudzysłów, ukośnik wsteczny i znaki sterujące są
// ucieczkami szesnastkowymi (CSS Syntax 3, § 4.3.7), więc nazwa nie może zamknąć reguły.
func cssString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r < 0x20 || r == 0x7F:
			b.WriteString(`\` + strconv.FormatInt(int64(r), 16) + " ")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
