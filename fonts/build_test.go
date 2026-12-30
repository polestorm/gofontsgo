package fonts

import (
	"encoding/binary"
	"sort"
)

// Builder of small sfnt files for tests: makes a valid file that tests can damage piece by piece.

type tableData struct {
	tag  string
	data []byte
}

// buildFont assembles the table directory and the tables (aligned to 4 bytes) in tag order.
func buildFont(version uint32, tables ...tableData) []byte {
	sort.Slice(tables, func(i, j int) bool { return tables[i].tag < tables[j].tag })
	n := len(tables)
	out := make([]byte, 12+16*n)
	binary.BigEndian.PutUint32(out, version)
	binary.BigEndian.PutUint16(out[4:], uint16(n))
	for i, t := range tables {
		off := len(out)
		rec := out[12+16*i:]
		copy(rec, t.tag)
		binary.BigEndian.PutUint32(rec[8:], uint32(off))
		binary.BigEndian.PutUint32(rec[12:], uint32(len(t.data)))
		out = append(out, t.data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	return out
}

func maxp(numGlyphs int) tableData {
	b := make([]byte, 6)
	binary.BigEndian.PutUint32(b, 0x00005000)
	binary.BigEndian.PutUint16(b[4:], uint16(numGlyphs))
	return tableData{"maxp", b}
}

func os2(weight int, italic bool) tableData {
	b := make([]byte, 96)
	binary.BigEndian.PutUint16(b[4:], uint16(weight))
	if italic {
		binary.BigEndian.PutUint16(b[62:], 1)
	}
	return tableData{"OS/2", b}
}

type encRecord struct {
	platform, encoding uint16
	sub                []byte
}

func cmapTable(recs ...encRecord) tableData {
	b := make([]byte, 4+8*len(recs))
	binary.BigEndian.PutUint16(b[2:], uint16(len(recs)))
	for i, r := range recs {
		binary.BigEndian.PutUint16(b[4+8*i:], r.platform)
		binary.BigEndian.PutUint16(b[6+8*i:], r.encoding)
		binary.BigEndian.PutUint32(b[8+8*i:], uint32(len(b)))
		b = append(b, r.sub...)
	}
	return tableData{"cmap", b}
}

// seg4 is a format 4 segment: glyphs == nil means idRangeOffset 0 (delta only).
type seg4 struct {
	start, end uint16
	delta      uint16
	glyphs     []uint16
}

func format4Sub(segs ...seg4) []byte {
	segX2 := 2 * len(segs)
	b := make([]byte, 16+4*segX2)
	binary.BigEndian.PutUint16(b, 4)
	binary.BigEndian.PutUint16(b[6:], uint16(segX2))
	k := 0 // position in glyphIdArray (in elements)
	var arr []byte
	for i, s := range segs {
		binary.BigEndian.PutUint16(b[14+2*i:], s.end)
		binary.BigEndian.PutUint16(b[16+segX2+2*i:], s.start)
		binary.BigEndian.PutUint16(b[16+2*segX2+2*i:], s.delta)
		if s.glyphs != nil {
			binary.BigEndian.PutUint16(b[16+3*segX2+2*i:], uint16(segX2-2*i+2*k))
			for _, g := range s.glyphs {
				arr = binary.BigEndian.AppendUint16(arr, g)
				k++
			}
		}
	}
	b = append(b, arr...)
	binary.BigEndian.PutUint16(b[2:], uint16(len(b)))
	return b
}

type group12 struct{ start, end, glyph uint32 }

func format12Sub(groups ...group12) []byte {
	b := make([]byte, 16+12*len(groups))
	binary.BigEndian.PutUint16(b, 12)
	binary.BigEndian.PutUint32(b[4:], uint32(len(b)))
	binary.BigEndian.PutUint32(b[12:], uint32(len(groups)))
	for i, g := range groups {
		binary.BigEndian.PutUint32(b[16+12*i:], g.start)
		binary.BigEndian.PutUint32(b[20+12*i:], g.end)
		binary.BigEndian.PutUint32(b[24+12*i:], g.glyph)
	}
	return b
}

// sampleFormat4 maps A–C → 1–3 (delta), a → 5 and b → 0 (glyphIdArray), terminator 0xFFFF.
func sampleFormat4() []byte {
	return format4Sub(
		seg4{start: 'A', end: 'C', delta: d16(1 - 'A')},
		seg4{start: 'a', end: 'b', glyphs: []uint16{5, 0}},
		seg4{start: 0xFFFF, end: 0xFFFF, delta: 1},
	)
}

// sampleFormat12 maps A–C → 1–3 and U+1F600–U+1F601 → 7–8.
func sampleFormat12() []byte {
	return format12Sub(group12{'A', 'C', 1}, group12{0x1F600, 0x1F601, 7})
}

func sampleFont() []byte {
	return buildFont(versionTrueType, maxp(10), os2(400, false),
		cmapTable(encRecord{3, 1, sampleFormat4()}, encRecord{3, 10, sampleFormat12()}))
}

// d16 turns a delta into uint16 modulo 65536, as format 4 stores it.
func d16(v int) uint16 { return uint16(v) }
