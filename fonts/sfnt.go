package fonts

import (
	"encoding/binary"
	"sort"
)

// Katalog tablic sfnt według specyfikacji OpenType, rozdział „Organization of an OpenType font”: nagłówek
// 12 bajtów (sfntVersion, numTables, searchRange, entrySelector, rangeShift), potem numTables rekordów po
// 16 bajtów (tag, checksum, offset, length). Pola wyszukiwania i sumy kontrolne nie wpływają na odczyt,
// więc ich nie sprawdzamy; wszystko, co wpływa na odczyt, jest sprawdzane albo odrzucane.

const (
	versionTrueType = 0x00010000
	versionApple    = 0x74727565 // 'true'
	versionCFF      = 0x4F54544F // 'OTTO'
)

// sfnt to sprawdzony katalog tablic jednego pliku.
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
	// Tablice nie mogą na siebie nachodzić: wtedy te same bajty miałyby dwa znaczenia.
	sort.Slice(spans, func(i, j int) bool { return spans[i].off < spans[j].off })
	for i := 1; i < len(spans); i++ {
		if spans[i].off < spans[i-1].end {
			return nil, fail(codeSFNTTable, "tables "+quote(spans[i-1].tag)+" and "+quote(spans[i].tag)+" overlap")
		}
	}
	return f, nil
}

// table zwraca tablicę o danym znaczniku albo błąd SFNT_TABLE, gdy jej nie ma.
func (f *sfnt) table(tag string) ([]byte, error) {
	t, ok := f.tables[tag]
	if !ok {
		return nil, fail(codeSFNTTable, "table "+quote(tag)+" is missing")
	}
	return t, nil
}

// numGlyphs czyta liczbę glifów z tablicy maxp (pole na przesunięciu 4 w wersjach 0.5 i 1.0).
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

// faceInfo to pola tablicy OS/2 i fvar, którymi testy sprawdzają opis kroju w pakiecie rodziny.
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
