package fonts

// Access to internals for the external tests (fonts_test, which import the family packages).

// Inspect returns the weight, the italic flag and whether the file has an fvar table.
func Inspect(data []byte) (weight int, italic, variable bool, err error) {
	i, err := inspect(data)
	return i.weight, i.italic, i.variable, err
}

// Codes are all error codes of the package.
var Codes = allCodes
