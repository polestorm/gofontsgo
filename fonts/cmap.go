package fonts

import (
	"encoding/binary"
	"sort"
	"strconv"
)

// The cmap table per the OpenType specification, chapter "cmap — Character to Glyph Index Mapping Table".
// One Unicode subtable is read, in this order: (3,10) and (0,4) in format 12 (all of Unicode), then (3,1)
// and (0,3) in format 4 (BMP). The whole subtable is checked when read, every resulting glyph index included,
// against maxp.numGlyphs, so a later lookup cannot reach outside the data.

// charMap is a checked subtable: rune → glyph index (0 = no glyph).
type charMap interface {
	glyph(r rune) uint32
}

// Covers returns the characters of runes that the face does not map to a glyph (glyph 0, ".notdef", counts as
// not mapped), in the order given, each once. It reads the face's cmap table and fails with an *Error when
// the file is not a TrueType/OpenType font or its cmap is damaged or unsupported.
func Covers(face Face, runes []rune) ([]rune, error) {
	cm, err := parseCmap(face.Data)
	if err != nil {
		return nil, err
	}
	var missing []rune
	seen := map[rune]bool{}
	for _, r := range runes {
		if cm.glyph(r) == 0 && !seen[r] {
			seen[r] = true
			missing = append(missing, r)
		}
	}
	return missing, nil
}

func parseCmap(data []byte) (charMap, error) {
	f, err := parseSFNT(data)
	if err != nil {
		return nil, err
	}
	numGlyphs, err := f.numGlyphs()
	if err != nil {
		return nil, err
	}
	t, err := f.table("cmap")
	if err != nil {
		return nil, err
	}
	if len(t) < 4 {
		return nil, fail(codeCmapCorrupt, "cmap header is truncated")
	}
	n := int(binary.BigEndian.Uint16(t[2:]))
	if 4+8*n > len(t) {
		return nil, fail(codeCmapCorrupt, "cmap encoding records do not fit the table")
	}
	// offsets[k] is the offset of the subtable for the k-th pair of preferred; 0 = none.
	preferred := [...]struct{ platform, encoding, format uint16 }{
		{3, 10, 12}, {0, 4, 12}, {3, 1, 4}, {0, 3, 4},
	}
	var offsets [len(preferred)]uint32
	unicode := false
	for i := 0; i < n; i++ {
		rec := t[4+8*i:]
		p, e, off := binary.BigEndian.Uint16(rec), binary.BigEndian.Uint16(rec[2:]), binary.BigEndian.Uint32(rec[4:])
		for k, pr := range preferred {
			if p == pr.platform && e == pr.encoding {
				if uint64(off)+2 > uint64(len(t)) {
					return nil, fail(codeCmapCorrupt, "subtable offset lies outside the cmap table")
				}
				unicode = true
				if offsets[k] == 0 && binary.BigEndian.Uint16(t[off:]) == pr.format {
					offsets[k] = off
				}
			}
		}
	}
	for k, pr := range preferred {
		if offsets[k] == 0 {
			continue
		}
		sub := t[offsets[k]:]
		if pr.format == 12 {
			return parseFormat12(sub, numGlyphs)
		}
		return parseFormat4(sub, numGlyphs)
	}
	if unicode {
		return nil, fail(codeCmapFormat, "the Unicode cmap subtables use formats other than 4 and 12")
	}
	return nil, fail(codeCmapMissing, "no Unicode cmap subtable (3,10), (0,4), (3,1) or (0,3)")
}

// format4 is a segmented subtable (BMP): segments [start, end] increasing, the last one ends at 0xFFFF.
type format4 struct {
	sub                          []byte // the subtable cut to its length field
	end, start, delta, rangeOffs []uint16
	rangePos                     int // offset of the idRangeOffset array in sub
}

func parseFormat4(sub []byte, numGlyphs int) (charMap, error) {
	if len(sub) < 14 {
		return nil, fail(codeCmapCorrupt, "format 4 header is truncated")
	}
	length := int(binary.BigEndian.Uint16(sub[2:]))
	segX2 := int(binary.BigEndian.Uint16(sub[6:]))
	if length > len(sub) {
		return nil, fail(codeCmapCorrupt, "format 4 length lies outside the cmap table")
	}
	if segX2 == 0 || segX2%2 != 0 || 16+4*segX2 > length {
		return nil, fail(codeCmapCorrupt, "format 4 segment count does not fit the subtable")
	}
	sub = sub[:length]
	segs := segX2 / 2
	m := &format4{sub: sub, rangePos: 16 + 3*segX2}
	read := func(pos int) []uint16 {
		v := make([]uint16, segs)
		for i := range v {
			v[i] = binary.BigEndian.Uint16(sub[pos+2*i:])
		}
		return v
	}
	m.end = read(14)
	m.start = read(16 + segX2)
	m.delta = read(16 + 2*segX2)
	m.rangeOffs = read(m.rangePos)
	if m.end[segs-1] != 0xFFFF {
		return nil, fail(codeCmapCorrupt, "format 4 last segment does not end at U+FFFF")
	}
	for i := 0; i < segs; i++ {
		if m.start[i] > m.end[i] || i > 0 && m.start[i] <= m.end[i-1] {
			return nil, fail(codeCmapCorrupt, "format 4 segment "+strconv.Itoa(i)+" is empty, unordered or overlaps the previous one")
		}
		if ro := int(m.rangeOffs[i]); ro != 0 {
			// glyphIdArray is addressed from the field idRangeOffset[i]; the whole segment range must lie in the subtable.
			last := m.rangePos + 2*i + ro + 2*int(m.end[i]-m.start[i])
			if ro%2 != 0 || last+2 > length {
				return nil, fail(codeCmapCorrupt, "format 4 segment "+strconv.Itoa(i)+" points outside the glyph array")
			}
		}
		// Segment 0xFFFF is often only an end marker; the glyph index of every character of a segment is checked.
		for c := int(m.start[i]); c <= int(m.end[i]); c++ {
			if g := m.lookup(i, uint16(c)); int(g) >= numGlyphs {
				return nil, fail(codeCmapCorrupt, "format 4 maps U+"+strconv.FormatInt(int64(c), 16)+" to a glyph beyond maxp.numGlyphs")
			}
		}
	}
	return m, nil
}

func (m *format4) lookup(i int, c uint16) uint16 {
	if m.rangeOffs[i] == 0 {
		return c + m.delta[i] // modulo 65536, as in the specification
	}
	pos := m.rangePos + 2*i + int(m.rangeOffs[i]) + 2*int(c-m.start[i])
	g := binary.BigEndian.Uint16(m.sub[pos:])
	if g == 0 {
		return 0
	}
	return g + m.delta[i]
}

func (m *format4) glyph(r rune) uint32 {
	if r < 0 || r > 0xFFFF {
		return 0
	}
	c := uint16(r)
	i := sort.Search(len(m.end), func(i int) bool { return m.end[i] >= c })
	if i == len(m.end) || m.start[i] > c {
		return 0
	}
	return uint32(m.lookup(i, c))
}

// format12 holds sequential groups [startChar, endChar] → startGlyph…, increasing and disjoint.
type format12 struct {
	start, end, glyph0 []uint32
}

func parseFormat12(sub []byte, numGlyphs int) (charMap, error) {
	if len(sub) < 16 {
		return nil, fail(codeCmapCorrupt, "format 12 header is truncated")
	}
	length := uint64(binary.BigEndian.Uint32(sub[4:]))
	n := uint64(binary.BigEndian.Uint32(sub[12:]))
	if length > uint64(len(sub)) || 16+12*n > length {
		return nil, fail(codeCmapCorrupt, "format 12 groups do not fit the subtable")
	}
	m := &format12{start: make([]uint32, n), end: make([]uint32, n), glyph0: make([]uint32, n)}
	for i := uint64(0); i < n; i++ {
		g := sub[16+12*i:]
		s, e, g0 := binary.BigEndian.Uint32(g), binary.BigEndian.Uint32(g[4:]), binary.BigEndian.Uint32(g[8:])
		if s > e || e > 0x10FFFF || i > 0 && s <= m.end[i-1] {
			return nil, fail(codeCmapCorrupt, "format 12 group "+strconv.FormatUint(i, 10)+" is empty, unordered, overlaps the previous one or lies beyond U+10FFFF")
		}
		if uint64(g0)+uint64(e-s) >= uint64(numGlyphs) {
			return nil, fail(codeCmapCorrupt, "format 12 group "+strconv.FormatUint(i, 10)+" maps to glyphs beyond maxp.numGlyphs")
		}
		m.start[i], m.end[i], m.glyph0[i] = s, e, g0
	}
	return m, nil
}

func (m *format12) glyph(r rune) uint32 {
	if r < 0 {
		return 0
	}
	c := uint32(r)
	i := sort.Search(len(m.end), func(i int) bool { return m.end[i] >= c })
	if i == len(m.end) || m.start[i] > c {
		return 0
	}
	return m.glyph0[i] + (c - m.start[i])
}
