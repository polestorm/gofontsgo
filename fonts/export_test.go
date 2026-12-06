package fonts

// Dostęp testów zewnętrznych (fonts_test, które importują pakiety rodzin) do części wewnętrznych.

// Inspect zwraca wagę, kursywę i obecność tablicy fvar pliku.
func Inspect(data []byte) (weight int, italic, variable bool, err error) {
	i, err := inspect(data)
	return i.weight, i.italic, i.variable, err
}

// Codes to wszystkie kody błędów pakietu.
var Codes = allCodes
