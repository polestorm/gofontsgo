package project

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/polestorm/gofontsgo"

// TestImports pilnuje reguł importu biblioteki: tylko biblioteka standardowa i własne pakiety, bez unsafe;
// pakiet rodziny (każdy poza fonts, fonts/… i internal/…) importuje tylko embed i pakiet fonts, żeby import
// jednej rodziny nie wciągał danych innej; pakiet fonts nie importuje os ani net/…, żeby program, który tylko
// robi PDF, nie niósł serwera HTTP (ADR 0003). Sprawdza też, że go.mod nie ma require.
// Narzędzia w tools/ są osobnymi modułami i nie podlegają tym regułom.
// REQ: API-002
func TestImports(t *testing.T) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(gomod), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "require") {
			t.Errorf("go.mod has a require section: %q", line)
		}
	}

	checked := 0
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "tools" || p == "out" || p == "testdata" || (strings.HasPrefix(d.Name(), ".") && p != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		ast, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			t.Error(err)
			return nil
		}
		checked++
		pkg := filepath.ToSlash(filepath.Dir(p))
		family := pkg != "fonts" && !strings.HasPrefix(pkg, "fonts/") && pkg != "internal" && !strings.HasPrefix(pkg, "internal/")
		for _, im := range ast.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			first := strings.SplitN(path, "/", 2)[0]
			switch {
			case strings.Contains(first, ".") && !strings.HasPrefix(path, module+"/"):
				t.Errorf("%s imports %s from outside the standard library", p, path)
			case path == "unsafe":
				t.Errorf("%s imports unsafe", p)
			case family && path != "embed" && path != module+"/fonts":
				t.Errorf("%s: a family package may import only embed and %s/fonts, not %s", p, module, path)
			case pkg == "fonts" && (path == "os" || first == "net"):
				t.Errorf("%s: package fonts must not import %s", p, path)
			}
		}
		return nil
	})
	t.Logf("library files checked: %d", checked)
}
