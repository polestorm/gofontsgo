package fonts

// Error is the error type of the module. Code is stable and can be matched or translated by the caller; the
// message is English text for people and may change.
type Error struct {
	// Code is one of the codes listed in docs/errors.md, e.g. "CMAP_FORMAT".
	Code string
	// Msg describes the problem.
	Msg string
}

func (e *Error) Error() string { return "fonts: " + e.Code + ": " + e.Msg }

// Is reports whether target is an *Error with the same Code, so that
// errors.Is(err, &fonts.Error{Code: "CMAP_FORMAT"}) matches by code.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}

// Error codes; each has a row in docs/errors.md (checked by TestErrorCatalog).
const (
	codeSFNTHeader  = "SFNT_HEADER"
	codeSFNTTable   = "SFNT_TABLE"
	codeCmapMissing = "CMAP_MISSING"
	codeCmapFormat  = "CMAP_FORMAT"
	codeCmapCorrupt = "CMAP_CORRUPT"
)

var allCodes = []string{codeSFNTHeader, codeSFNTTable, codeCmapMissing, codeCmapFormat, codeCmapCorrupt}

func fail(code, msg string) error { return &Error{Code: code, Msg: msg} }
