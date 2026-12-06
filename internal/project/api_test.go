package project

import (
	"bytes"
	"flag"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var updateAPI = flag.Bool("update-api", false, "rewrite api/*.txt from the code")

// TestAPISnapshot: publiczne API każdego pakietu biblioteki (deklaracje eksportowane, bez komentarzy) jest
// zapisane we wzorcu api/<pakiet>.txt; zmiana API wymaga świadomego -update-api i jest widoczna w diffie.
// REQ: API-003
func TestAPISnapshot(t *testing.T) {
	var pkgs []string
	filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if p == "tools" || p == "internal" || p == "api" || p == "docs" || (strings.HasPrefix(d.Name(), ".") && p != ".") {
			return filepath.SkipDir
		}
		if m, _ := filepath.Glob(filepath.Join(p, "*.go")); len(m) > 0 {
			pkgs = append(pkgs, filepath.ToSlash(p))
		}
		return nil
	})
	if len(pkgs) == 0 {
		t.Fatal("no library packages")
	}
	want := map[string]bool{}
	for _, pkg := range pkgs {
		file := filepath.Join("api", strings.ReplaceAll(pkg, "/", "_")+".txt")
		want[file] = true
		got := apiOf(t, pkg)
		if *updateAPI {
			os.MkdirAll("api", 0o755)
			if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("%s: %v (run go test ./internal/project -run TestAPISnapshot -update-api)", pkg, err)
		} else if string(b) != got {
			t.Errorf("public API of %s differs from %s; if intended, run with -update-api\n%s", pkg, file, got)
		}
	}
	stale, _ := filepath.Glob("api/*.txt")
	for _, f := range stale {
		if !want[f] {
			t.Errorf("%s has no package", f)
		}
	}
}

// apiOf wypisuje eksportowane deklaracje pakietu w stałej kolejności, bez komentarzy i bez treści funkcji.
func apiOf(t *testing.T, dir string) string {
	fset := token.NewFileSet()
	parsed, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, p := range parsed {
		var files []*ast.File
		for _, f := range p.Files {
			files = append(files, f)
		}
		dp, err := doc.NewFromFiles(fset, files, "github.com/polestorm/gofontsgo/"+dir)
		if err != nil {
			t.Fatal(err)
		}
		print := func(n any) string {
			var b bytes.Buffer
			printer.Fprint(&b, fset, n)
			return strings.Join(strings.Fields(b.String()), " ")
		}
		values := func(vs []*doc.Value) {
			for _, v := range vs {
				for _, s := range v.Decl.Specs {
					vs := s.(*ast.ValueSpec)
					for _, n := range vs.Names {
						if n.IsExported() {
							typ := ""
							if vs.Type != nil {
								typ = " " + print(vs.Type)
							}
							lines = append(lines, v.Decl.Tok.String()+" "+n.Name+typ)
						}
					}
				}
			}
		}
		funcs := func(fs []*doc.Func) {
			for _, f := range fs {
				f.Decl.Body, f.Decl.Doc = nil, nil
				lines = append(lines, print(f.Decl))
			}
		}
		values(dp.Consts)
		values(dp.Vars)
		funcs(dp.Funcs)
		for _, ty := range dp.Types {
			ty.Decl.Doc = nil
			for _, s := range ty.Decl.Specs {
				ts := s.(*ast.TypeSpec)
				ts.Doc, ts.Comment = nil, nil
				if st, ok := ts.Type.(*ast.StructType); ok {
					var kept []*ast.Field
					for _, f := range st.Fields.List {
						f.Doc, f.Comment = nil, nil
						if len(f.Names) == 0 || f.Names[0].IsExported() {
							kept = append(kept, f)
						}
					}
					st.Fields.List = kept
				}
				lines = append(lines, "type "+print(ts))
			}
			values(ty.Consts)
			values(ty.Vars)
			funcs(ty.Funcs)
			funcs(ty.Methods)
		}
	}
	sort.Strings(lines)
	return "pkg " + dir + "\n" + strings.Join(lines, "\n") + "\n"
}
