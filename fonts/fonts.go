package fonts

// Style is the slant of a face.
type Style int

const (
	// Normal is an upright face.
	Normal Style = iota
	// Italic is an italic face.
	Italic
)

// String returns the CSS keyword of the style: "normal" or "italic".
func (s Style) String() string {
	if s == Italic {
		return "italic"
	}
	return "normal"
}

// Face is one font file of a family: one weight in one style.
type Face struct {
	// Weight is the weight on the CSS scale 100–900; it equals usWeightClass in the font's OS/2 table.
	Weight int
	// Style is Normal or Italic; it agrees with the italic bit of the font's OS/2 table.
	Style Style
	// FileName is the name of the file as published upstream, e.g. "NotoSans-Regular.ttf".
	FileName string
	// Data is the unchanged content of the file. It is shared by every user of the family and must not be
	// modified.
	Data []byte
}

// Family is a set of faces published under one name.
type Family struct {
	// Name is the name of the family in the CSS rules of this module (font-family). For most families it is
	// also the family name inside the font files; the narrow widths of Encode Sans are named here
	// "Encode Sans Semi Condensed" and "Encode Sans Condensed", while their files name all widths
	// "Encode Sans", so a PDF engine given the files (PDFFonts) knows them as "Encode Sans" with a
	// font-stretch.
	Name string
	// Faces lists the faces from the lightest to the heaviest, upright before italic.
	Faces []Face
	// CharSets lists the character sets every face of the family covers; a test checks the claim against the
	// files.
	CharSets []CharSet
	// License is the full text of the family's licence file (OFL.txt), copyright notice included.
	License string
	// Source is the upstream repository and the pinned commit the files come from, as
	// "https://github.com/<owner>/<repo>@<commit>".
	Source string
}
