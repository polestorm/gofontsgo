package fonts

// CharSet is a named list of characters to check with Covers.
type CharSet struct {
	// Name is a short English name of the set, e.g. "Polish".
	Name string
	// Chars holds the characters of the set, each once.
	Chars string
}

// Runes returns the characters of the set as a new slice.
func (c CharSet) Runes() []rune { return []rune(c.Chars) }

// Character sets used by the families of this module to declare their coverage.
var (
	// Polish holds the nine Polish letters with diacritics, upper and lower case.
	Polish = CharSet{Name: "Polish", Chars: "ĄĆĘŁŃÓŚŹŻąćęłńóśźż"}
	// Latin1 holds the printable characters of ISO 8859-1: U+0020–U+007E and U+00A0–U+00FF.
	Latin1 = CharSet{Name: "Latin1", Chars: latin1()}
	// Punctuation holds the quotation marks, dashes and ellipsis of Polish and English typography:
	// „ ” “ ‚ ‘ ’ « » – — …
	Punctuation = CharSet{Name: "Punctuation", Chars: "„”“‚‘’«»–—…"}
	// Currency holds the dollar, pound, yen and euro signs: $ £ ¥ €
	Currency = CharSet{Name: "Currency", Chars: "$£¥€"}
)

func latin1() string {
	var r []rune
	for c := rune(0x20); c <= 0x7E; c++ {
		r = append(r, c)
	}
	for c := rune(0xA0); c <= 0xFF; c++ {
		r = append(r, c)
	}
	return string(r)
}
