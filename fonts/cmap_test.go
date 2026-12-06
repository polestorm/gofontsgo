package fonts

import (
	"encoding/binary"
	"errors"
	"slices"
	"testing"
)

func glyphOf(t *testing.T, data []byte, r rune) uint32 {
	t.Helper()
	cm, err := parseCmap(data)
	if err != nil {
		t.Fatal(err)
	}
	return cm.glyph(r)
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if !errors.Is(err, &Error{Code: code}) {
		t.Errorf("error = %v, want code %s", err, code)
	}
}

// REQ: CMAP-002
func TestFormat4(t *testing.T) {
	font := buildFont(versionTrueType, maxp(10), cmapTable(encRecord{3, 1, sampleFormat4()}))
	for r, want := range map[rune]uint32{'A': 1, 'B': 2, 'C': 3, 'D': 0, '@': 0, 'a': 5, 'b': 0, 'c': 0, 0xFFFF: 0, 0x1F600: 0, -1: 0} {
		if got := glyphOf(t, font, r); got != want {
			t.Errorf("glyph(%U) = %d, want %d", r, got, want)
		}
	}
}

// REQ: CMAP-002
func TestFormat12(t *testing.T) {
	font := buildFont(versionTrueType, maxp(10), cmapTable(encRecord{3, 10, sampleFormat12()}))
	for r, want := range map[rune]uint32{'A': 1, 'C': 3, 'D': 0, 0x1F600: 7, 0x1F601: 8, 0x1F602: 0, 0x10FFFF: 0, -5: 0} {
		if got := glyphOf(t, font, r); got != want {
			t.Errorf("glyph(%U) = %d, want %d", r, got, want)
		}
	}
}

// REQ: CMAP-001
func TestSubtableChoice(t *testing.T) {
	f4A2 := format4Sub(seg4{start: 'A', end: 'A', delta: d16(2 - 'A')}, seg4{start: 0xFFFF, end: 0xFFFF, delta: 1})
	f12A3 := format12Sub(group12{'A', 'A', 3})
	f6 := []byte{0, 6, 0, 10, 0, 0, 0, 0x41, 0, 0}
	cases := []struct {
		name string
		recs []encRecord
		want uint32
		code string
	}{
		{"format 12 (3,10) before format 4 (3,1)", []encRecord{{3, 1, f4A2}, {3, 10, f12A3}}, 3, ""},
		{"format 12 (0,4) before format 4 (3,1)", []encRecord{{3, 1, f4A2}, {0, 4, f12A3}}, 3, ""},
		{"format 4 (0,3) alone", []encRecord{{0, 3, f4A2}}, 2, ""},
		{"(3,10) with format 4 falls back to (3,1)", []encRecord{{3, 10, f4A2}, {3, 1, f4A2}}, 2, ""},
		{"OpenType CFF file", nil, 0, ""},
		{"only format 6", []encRecord{{3, 1, f6}}, 0, codeCmapFormat},
		{"only Macintosh Roman", []encRecord{{1, 0, f4A2}}, 0, codeCmapMissing},
		{"Windows symbol encoding", []encRecord{{3, 0, f4A2}}, 0, codeCmapMissing},
	}
	for _, c := range cases {
		version := uint32(versionTrueType)
		recs := c.recs
		if recs == nil {
			version, recs = versionCFF, []encRecord{{3, 1, f4A2}}
			c.want = 2
		}
		font := buildFont(version, maxp(10), cmapTable(recs...))
		cm, err := parseCmap(font)
		if c.code != "" {
			wantCode(t, err, c.code)
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got := cm.glyph('A'); got != c.want {
			t.Errorf("%s: glyph('A') = %d, want %d", c.name, got, c.want)
		}
	}
}

// REQ: CMAP-004
func TestCovers(t *testing.T) {
	missing, err := Covers(Face{Data: sampleFont()}, []rune("AxBxyA😀"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []rune("xy"); !slices.Equal(missing, want) {
		t.Errorf("missing = %q, want %q", string(missing), string(want))
	}
	if _, err := Covers(Face{Data: []byte("not a font at all")}, []rune("A")); err == nil {
		t.Error("Covers accepted a file that is not a font")
	}
	for _, s := range []CharSet{Polish, Latin1, Punctuation, Currency} {
		r := s.Runes()
		if len(r) == 0 || len(r) != len(dedupe(r)) {
			t.Errorf("%s: empty or with repeated characters", s.Name)
		}
		r[0] = 'X' // kopia: zmiana nie dotyka zestawu
		if s.Runes()[0] == 'X' && s.Chars[0] != 'X' {
			t.Errorf("%s: Runes shares memory", s.Name)
		}
	}
	if n := len(Latin1.Runes()); n != 95+96 {
		t.Errorf("Latin1 has %d characters, want 191", n)
	}
	if n := len(Polish.Runes()); n != 18 {
		t.Errorf("Polish has %d characters, want 18", n)
	}
}

func dedupe(r []rune) []rune {
	s := slices.Clone(r)
	slices.Sort(s)
	return slices.Compact(s)
}

// REQ: FILE-005
func TestSFNTHeader(t *testing.T) {
	good := sampleFont()
	for _, tag := range []string{"wOFF", "wOF2", "ttcf", "\x00\x02\x00\x00", "<htm"} {
		bad := slices.Clone(good)
		copy(bad, tag)
		_, err := parseCmap(bad)
		wantCode(t, err, codeSFNTHeader)
	}
	apple := slices.Clone(good)
	copy(apple, "true")
	if _, err := parseCmap(apple); err != nil {
		t.Errorf("'true' sfnt version: %v", err)
	}
	info, err := inspect(buildFont(versionTrueType, maxp(1), os2(600, true), tableData{"fvar", make([]byte, 16)}))
	if err != nil || info.weight != 600 || !info.italic || !info.variable {
		t.Errorf("inspect = %+v, %v; want weight 600, italic, variable", info, err)
	}
}

// REQ: CMAP-003
func TestHostileFiles(t *testing.T) {
	put16 := func(b []byte, off int, v uint16) []byte {
		b = slices.Clone(b)
		binary.BigEndian.PutUint16(b[off:], v)
		return b
	}
	put32 := func(b []byte, off int, v uint32) []byte {
		b = slices.Clone(b)
		binary.BigEndian.PutUint32(b[off:], v)
		return b
	}
	font := func(subs ...encRecord) []byte { return buildFont(versionTrueType, maxp(10), cmapTable(subs...)) }
	f4, f12 := sampleFormat4(), sampleFormat12()
	good := font(encRecord{3, 1, f4})
	// Katalog tablic: rekord i-ty zaczyna się od 12+16*i; tablice w kolejności cmap, maxp.
	cmapOff := int(binary.BigEndian.Uint32(good[12+8:]))
	cases := []struct {
		name string
		data []byte
		code string
	}{
		{"empty", nil, codeSFNTHeader},
		{"no tables", put16(good, 4, 0), codeSFNTHeader},
		{"directory beyond the file", put16(good, 4, 200), codeSFNTHeader},
		{"table beyond the file", put32(good, 12+12, 1<<20), codeSFNTTable},
		{"table offset 2^32-1", put32(good, 12+8, 0xFFFFFFFF), codeSFNTTable},
		{"table over the directory", put32(good, 12+8, 4), codeSFNTTable},
		{"overlapping tables", put32(good, 12+16+8, uint32(cmapOff)), codeSFNTTable},
		{"duplicate tag", func() []byte { b := slices.Clone(good); copy(b[12+16:], "cmap"); return b }(), codeSFNTTable},
		{"no maxp", buildFont(versionTrueType, cmapTable(encRecord{3, 1, f4})), codeSFNTTable},
		{"no cmap", buildFont(versionTrueType, maxp(10)), codeSFNTTable},
		{"cmap records beyond the table", put16(good, cmapOff+2, 100), codeCmapCorrupt},
		{"subtable offset beyond the table", put32(good, cmapOff+8, 1<<20), codeCmapCorrupt},
		{"format 4 length beyond the table", font(encRecord{3, 1, put16(f4, 2, 0xFFF0)}), codeCmapCorrupt},
		{"format 4 odd segment count", font(encRecord{3, 1, put16(f4, 6, 5)}), codeCmapCorrupt},
		{"format 4 zero segments", font(encRecord{3, 1, put16(f4, 6, 0)}), codeCmapCorrupt},
		{"format 4 last segment not U+FFFF", font(encRecord{3, 1, format4Sub(seg4{start: 'A', end: 'B', delta: 1})}), codeCmapCorrupt},
		{"format 4 start after end", font(encRecord{3, 1, format4Sub(seg4{start: 'C', end: 'A'}, seg4{start: 0xFFFF, end: 0xFFFF, delta: 1})}), codeCmapCorrupt},
		{"format 4 overlapping segments", font(encRecord{3, 1, format4Sub(seg4{start: 'A', end: 'C', delta: 1}, seg4{start: 'B', end: 'D', delta: 1}, seg4{start: 0xFFFF, end: 0xFFFF, delta: 1})}), codeCmapCorrupt},
		{"format 4 range offset beyond the array", font(encRecord{3, 1, put16(f4, 16+3*6+2, 0x7FF0)}), codeCmapCorrupt},
		{"format 4 odd range offset", font(encRecord{3, 1, put16(f4, 16+3*6+2, 7)}), codeCmapCorrupt},
		{"format 4 glyph beyond numGlyphs", buildFont(versionTrueType, maxp(3), cmapTable(encRecord{3, 1, f4})), codeCmapCorrupt},
		{"format 12 groups beyond the subtable", font(encRecord{3, 10, put32(f12, 12, 1000)}), codeCmapCorrupt},
		{"format 12 group count overflow", font(encRecord{3, 10, put32(f12, 12, 0xFFFFFFFF)}), codeCmapCorrupt},
		{"format 12 length beyond the table", font(encRecord{3, 10, put32(f12, 4, 1<<30)}), codeCmapCorrupt},
		{"format 12 unordered groups", font(encRecord{3, 10, format12Sub(group12{'D', 'E', 1}, group12{'A', 'B', 1})}), codeCmapCorrupt},
		{"format 12 overlapping groups", font(encRecord{3, 10, format12Sub(group12{'A', 'C', 1}, group12{'C', 'E', 1})}), codeCmapCorrupt},
		{"format 12 beyond U+10FFFF", font(encRecord{3, 10, format12Sub(group12{0x10FFFF, 0x110000, 1})}), codeCmapCorrupt},
		{"format 12 glyph beyond numGlyphs", font(encRecord{3, 10, format12Sub(group12{'A', 'Z', 1})}), codeCmapCorrupt},
		{"format 12 glyph overflow", font(encRecord{3, 10, format12Sub(group12{'A', 'B', 0xFFFFFFFF})}), codeCmapCorrupt},
	}
	for _, c := range cases {
		_, err := parseCmap(c.data)
		if !errors.Is(err, &Error{Code: c.code}) {
			t.Errorf("%s: error = %v, want code %s", c.name, err, c.code)
		}
	}
	// Każdy przedrostek poprawnego pliku: błąd ze znanym kodem albo poprawny odczyt, nigdy panika.
	full := sampleFont()
	for n := 0; n < len(full); n++ {
		_, err := parseCmap(full[:n])
		if err == nil {
			continue // przedrostek bez samego wyrównania po ostatniej tablicy jest poprawnym plikiem
		}
		var e *Error
		if !errors.As(err, &e) || !slices.Contains(allCodes, e.Code) {
			t.Fatalf("prefix of %d bytes: error = %v, want a coded error", n, err)
		}
	}
}

// FuzzCmap: dowolne bajty dają błąd ze znanym kodem albo mapę, której wyszukiwanie nie panikuje
// i zwraca numery glifów mniejsze niż maxp.numGlyphs.
// REQ: CMAP-003
func FuzzCmap(f *testing.F) {
	f.Add(sampleFont())
	f.Add(buildFont(versionCFF, maxp(10), cmapTable(encRecord{0, 3, sampleFormat4()})))
	f.Add(buildFont(versionTrueType, maxp(10), cmapTable(encRecord{0, 4, sampleFormat12()})))
	f.Fuzz(func(t *testing.T, data []byte) {
		cm, err := parseCmap(data)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) || !slices.Contains(allCodes, e.Code) {
				t.Fatalf("error without a known code: %v", err)
			}
			return
		}
		f, _ := parseSFNT(data)
		n, _ := f.numGlyphs()
		for _, r := range []rune{-1, 0, 'A', 'a', 0xFFFF, 0x10000, 0x1F600, 0x10FFFF, 0x110000} {
			if g := cm.glyph(r); g != 0 && int(g) >= n {
				t.Fatalf("glyph(%U) = %d, numGlyphs %d", r, g, n)
			}
		}
	})
}
