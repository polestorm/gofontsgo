package fonts

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func sampleFamily() Family {
	return Family{Name: "Sample Sans", Faces: []Face{
		{Weight: 400, Style: Normal, FileName: "Sample-Regular.ttf", Data: sampleFont()},
		{Weight: 700, Style: Italic, FileName: "Sample-BoldItalic.otf", Data: buildFont(versionCFF, maxp(10), cmapTable(encRecord{3, 1, sampleFormat4()}))},
	}}
}

var rule = regexp.MustCompile(`@font-face\{font-family:"([^"]*)";font-style:(normal|italic);font-weight:(\d+);font-display:swap;src:url\("?([^)"]*)"?\) format\("(truetype|opentype)"\);\}\n`)

// REQ: USE-001
func TestCSSDataURL(t *testing.T) {
	fam := sampleFamily()
	css := CSSDataURL(fam)
	if css != CSSDataURL(fam) {
		t.Fatal("output differs between calls")
	}
	rules := rule.FindAllStringSubmatch(css, -1)
	if len(rules) != 2 || len(strings.Join(rule.FindAllString(css, -1), "")) != len(css) {
		t.Fatalf("CSS is not two well-formed rules:\n%.300s", css)
	}
	want := [][2]string{{"normal", "400"}, {"italic", "700"}}
	mimes := []string{"data:font/ttf;base64,", "data:font/otf;base64,"}
	formats := []string{"truetype", "opentype"}
	for i, r := range rules {
		if r[1] != "Sample Sans" || r[2] != want[i][0] || r[3] != want[i][1] || r[5] != formats[i] {
			t.Errorf("rule %d: %q", i, r[:4])
		}
		b64, ok := strings.CutPrefix(r[4], mimes[i])
		data, err := base64.StdEncoding.DecodeString(b64)
		if !ok || err != nil || !bytes.Equal(data, fam.Faces[i].Data) {
			t.Errorf("rule %d: src does not carry the file (%v)", i, err)
		}
	}
	if CSSDataURL() != "" {
		t.Error("no families: want empty CSS")
	}
}

// REQ: USE-001
func TestCSSString(t *testing.T) {
	for in, want := range map[string]string{
		"Noto Sans":       `"Noto Sans"`,
		`a"b`:             `"a\22 b"`,
		`a\b`:             `"a\5c b"`,
		"a\nb}":           `"a\a b}"`,
		"Zażółć":          `"Zażółć"`,
		`x";}body{color:`: `"x\22 ;}body{color:"`,
	} {
		if got := cssString(in); got != want {
			t.Errorf("cssString(%q) = %s, want %s", in, got, want)
		}
	}
}

// REQ: USE-001
func TestCSS(t *testing.T) {
	css := CSS(func(f Face) string { return `/x/"` + f.FileName }, sampleFamily())
	rules := rule.FindAllStringSubmatch(css, -1)
	if len(rules) != 2 || rules[0][4] != `/x/\22 Sample-Regular.ttf` {
		t.Errorf("CSS with a custom URL:\n%s", css)
	}
}

// REQ: USE-004
func TestPDFFonts(t *testing.T) {
	fam := sampleFamily()
	got := PDFFonts(fam, fam)
	if len(got) != 4 || got[0].Name != "Sample-Regular.ttf" || got[3].Name != "Sample-BoldItalic.otf" || !bytes.Equal(got[1].Data, fam.Faces[1].Data) {
		t.Errorf("PDFFonts = %d fonts %v", len(got), got)
	}
	if PDFFonts() != nil {
		t.Error("no families: want nil")
	}
}
