// Command size measures how much a Go program grows when it imports a family package of this module (K5).
// For each case it builds a small program in a temporary directory with
// CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" and compares its size with a program that imports only
// fmt. The growth minus the bytes of the embedded files (fonts and licence) is the overhead: the code of
// package fonts (and of fontserver with net/http, in its own row) plus what the linker adds.
//
//	cd tools/size && go run . -root ../.. [-o ../../docs/results/size.md]
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Case is one program: the packages it imports and the expression it prints, which keeps the families in the
// binary.
type Case struct {
	Name    string
	Imports []string
	Use     string
	// Files are the embedded files the case should carry, relative to the repository root.
	Files []string
}

var cases = []Case{
	{"fonts only", []string{"fonts"}, "len(fonts.PDFFonts())", nil},
	{"notosans", []string{"fonts", "notosans"}, "len(fonts.PDFFonts(notosans.Family))", glob("notosans")},
	{"notosansmono", []string{"fonts", "notosansmono"}, "len(fonts.PDFFonts(notosansmono.Family))", glob("notosansmono")},
	{"encodesans", []string{"fonts", "encodesans"}, "len(fonts.PDFFonts(encodesans.Family))", glob("encodesans")},
	{"encodesanssemicondensed", []string{"fonts", "encodesanssemicondensed"}, "len(fonts.PDFFonts(encodesanssemicondensed.Family))", glob("encodesanssemicondensed")},
	{"encodesanscondensed", []string{"fonts", "encodesanscondensed"}, "len(fonts.PDFFonts(encodesanscondensed.Family))", glob("encodesanscondensed")},
	{"jetbrainsmono", []string{"fonts", "jetbrainsmono"}, "len(fonts.PDFFonts(jetbrainsmono.Family))", glob("jetbrainsmono")},
	{"fonts/fontserver + jetbrainsmono", []string{"fonts/fontserver", "jetbrainsmono"}, "fontserver.Handler(jetbrainsmono.Family) != nil", glob("jetbrainsmono")},
}

// glob lists the files a family package embeds: fonts and OFL.txt (the licence is embedded once per package).
func glob(dir string) []string { return []string{dir + "/*.ttf", dir + "/*.otf", dir + "/OFL.txt"} }

// Result is the measurement of one case.
type Result struct {
	Case                    Case
	Binary, Growth, Payload int64
	Overhead                int64
}

func main() {
	root := flag.String("root", "../..", "repository root")
	out := flag.String("o", "", "write the result as Markdown to this file (default: standard output)")
	flag.Parse()
	results, base, err := Measure(*root, cases)
	if err != nil {
		fmt.Fprintln(os.Stderr, "size:", err)
		os.Exit(1)
	}
	w := io.Writer(os.Stdout)
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "size:", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}
	report(w, results, base)
}

// Measure builds the base program and one program per case and returns the results and the base size.
func Measure(root string, cs []Case) ([]Result, int64, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, err
	}
	tmp, err := os.MkdirTemp("", "gofontsgo-size-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(tmp)
	gomod := "module sizeprobe\n\ngo 1.26\n\nrequire github.com/polestorm/gofontsgo v0.0.0\n\nreplace github.com/polestorm/gofontsgo => " + root + "\n"
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(gomod), 0o644); err != nil {
		return nil, 0, err
	}
	base, err := build(tmp, "base", nil, "1")
	if err != nil {
		return nil, 0, err
	}
	var results []Result
	for _, c := range cs {
		size, err := build(tmp, fmt.Sprint(len(results)), c.Imports, c.Use)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %v", c.Name, err)
		}
		var payload int64
		for _, pattern := range c.Files {
			files, _ := filepath.Glob(filepath.Join(root, pattern))
			for _, f := range files {
				st, err := os.Stat(f)
				if err != nil {
					return nil, 0, err
				}
				payload += st.Size()
			}
		}
		results = append(results, Result{Case: c, Binary: size, Growth: size - base, Payload: payload, Overhead: size - base - payload})
	}
	return results, base, nil
}

func build(tmp, name string, imports []string, use string) (int64, error) {
	dir := filepath.Join(tmp, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	var src strings.Builder
	src.WriteString("package main\n\nimport (\n\t\"fmt\"\n")
	for _, p := range imports {
		src.WriteString("\t\"github.com/polestorm/gofontsgo/" + p + "\"\n")
	}
	src.WriteString(")\n\nfunc main() { fmt.Println(" + use + ") }\n")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src.String()), 0o644); err != nil {
		return 0, err
	}
	exe := filepath.Join(dir, "probe")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", exe, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("go build: %v\n%s", err, out)
	}
	st, err := os.Stat(exe)
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

func report(w io.Writer, results []Result, base int64) {
	goVersion, _ := exec.Command("go", "env", "GOVERSION").Output()
	fmt.Fprintf(w, "# Binary size\n\n")
	fmt.Fprintf(w, "Measured by `tools/size` (`cd tools/size && go run . -root ../.. -o ../../docs/results/size.md`) with %s on %s/%s, `CGO_ENABLED=0 go build -trimpath -ldflags=\"-s -w\"`. A program that imports only `fmt` is %d bytes; each row is a program that also imports the packages named. Payload is the size of the files the package embeds (fonts and OFL.txt); overhead is growth minus payload. Fingerprint of the case list: %s.\n\n",
		strings.TrimSpace(string(goVersion)), runtime.GOOS, runtime.GOARCH, base, fingerprint())
	fmt.Fprintln(w, "| Case | Binary | Growth | Payload | Overhead |")
	fmt.Fprintln(w, "|---|---:|---:|---:|---:|")
	for _, r := range results {
		fmt.Fprintf(w, "| %s | %d | %d | %d | %d |\n", r.Case.Name, r.Binary, r.Growth, r.Payload, r.Overhead)
	}
}

func fingerprint() string {
	h := sha256.New()
	for _, c := range cases {
		fmt.Fprintf(h, "%s|%v|%s\n", c.Name, c.Imports, c.Use)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
