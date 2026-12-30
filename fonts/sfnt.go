package fonts

import (
	"encoding/binary"
	"sort"
)

// The sfnt table directory per the OpenType specification, chapter "Organization of an OpenType font": a
// 12-byte header (sfntVersion, numTables, searchRange, entrySelector, rangeShift), then numTables records of
// 16 bytes (tag, checksum, offset, length). The search fields and checksums do not affect reading, so they
// are not checked; everything that affects reading is checked or rejected.

const (
	versionTrueType = 0x00010000
	versionApple    = 0x74727565 // 'true'
	versionCFF      = 0x4F54544F // 'OTTO'
)

// sfnt is the checked table directory of one file.
type sfnt struct {
	data   []byte
	tables map[string][]byte
}

func parseSFNT(data []byte) (*sfnt, error) {
	if len(data) < 12 {
		return nil, fail(codeSFNTHeader, "file shorter than the sfnt header")
	}
	switch v := binary.BigEndian.Uint32(data); v {
	case versionTrueType, versionApple, versionCFF:
	case 0x774F4646, 0x774F4632: // 'wOFF', 'wOF2'
		return nil, fail(codeSFNTHeader, "WOFF and WOFF2 files are not supported, only TrueType and OpenType")
	case 0x74746366: // 'ttcf'
		return nil, fail(codeSFNTHeader, "font collections are not supported")
	default:
		return nil, fail(codeSFNTHeader, "not a TrueType or OpenType file")
	}
	n := int(binary.BigEndian.Uint16(data[4:]))
	dirEnd := 12 + 16*n
	if n == 0 || dirEnd > len(data) {
		return nil, fail(codeSFNTHeader, "table directory does not fit the file")
	}
	type span struct {
		tag      string
		off, end uint64
	}
	spans := make([]span, 0, n)
	f := &sfnt{data: data, tables: make(map[string][]byte, n)}
	for i := 0; i < n; i++ {
		rec := data[12+16*i:]
		tag := string(rec[:4])
		off := uint64(binary.BigEndian.Uint32(rec[8:]))
		length := uint64(binary.BigEndian.Uint32(rec[12:]))
		if off < uint64(dirEnd) || off+length > uint64(len(data)) {
			return nil, fail(codeSFNTTable, "table "+quote(tag)+" lies outside the file or over the table directory")
		}
		if _, dup := f.tables[tag]; dup {
			return nil, fail(codeSFNTTable, "table "+quote(tag)+" appears twice")
		}
		f.tables[tag] = data[off : off+length]
		if length > 0 {
			spans = append(spans, span{tag, off, off + length})
		}
	}
	// Tables must not overlap: the same bytes would then have two meanings.
	sort.Slice(spans, func(i, j int) bool { return spans[i].off < spans[j].off })
	for i := 1; i < len(spans); i++ {
		if spans[i].off < spans[i-1].end {
			return nil, fail(codeSFNTTable, "tables "+quote(spans[i-1].tag)+" and "+quote(spans[i].tag)+" overlap")
		}
	}
	return f, nil
}

// table returns the table with the given tag, or an SFNT_TABLE error when there is none.
func (f *sfnt) table(tag string) ([]byte, error) {
	t, ok := f.tables[tag]
	if !ok {
		return nil, fail(codeSFNTTable, "table "+quote(tag)+" is missing")
	}
	return t, nil
}

// numGlyphs reads the number of glyphs from the maxp table (the field at offset 4 in versions 0.5 and 1.0).
func (f *sfnt) numGlyphs() (int, error) {
	t, err := f.table("maxp")
	if err != nil {
		return 0, err
	}
	if len(t) < 6 {
		return 0, fail(codeSFNTTable, "table 'maxp' is too short")
	}
	return int(binary.BigEndian.Uint16(t[4:])), nil
}

// faceInfo holds the fields of OS/2 and fvar that tests use to check the description of a face in its package.
type faceInfo struct {
	weight   int
	italic   bool
	variable bool
}

func inspect(data []byte) (faceInfo, error) {
	f, err := parseSFNT(data)
	if err != nil {
		return faceInfo{}, err
	}
	os2, err := f.table("OS/2")
	if err != nil {
		return faceInfo{}, err
	}
	if len(os2) < 64 {
		return faceInfo{}, fail(codeSFNTTable, "table 'OS/2' is too short")
	}
	_, variable := f.tables["fvar"]
	return faceInfo{
		weight:   int(binary.BigEndian.Uint16(os2[4:])),    // usWeightClass
		italic:   binary.BigEndian.Uint16(os2[62:])&1 != 0, // fsSelection bit 0: ITALIC
		variable: variable,
	}, nil
}

func quote(tag string) string {
	b := []byte(tag)
	for i, c := range b {
		if c < 0x20 || c > 0x7E {
			b[i] = '?'
		}
	}
	return "'" + string(b) + "'"
}
