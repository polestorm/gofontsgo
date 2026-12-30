package fonts_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/gofontsgo/encodesans"
	"github.com/polestorm/gofontsgo/encodesanscondensed"
	"github.com/polestorm/gofontsgo/encodesanssemicondensed"
	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/jetbrainsmono"
	"github.com/polestorm/gofontsgo/notosans"
	"github.com/polestorm/gofontsgo/notosansmono"
)

// packages lists every family package with its families; TestFamilyPackagesListed makes sure no directory
// with a manifest.json is left out.
var packages = []struct {
	dir      string
	families []fonts.Family
}{
	{"encodesans", []fonts.Family{encodesans.Family}},
	{"encodesanscondensed", []fonts.Family{encodesanscondensed.Family}},
	{"encodesanssemicondensed", []fonts.Family{encodesanssemicondensed.Family}},
	{"jetbrainsmono", []fonts.Family{jetbrainsmono.Family}},
	{"notosans", []fonts.Family{notosans.Family}},
	{"notosansmono", []fonts.Family{notosansmono.Family}},
}

type manifest struct {
	Files []struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

// pinned is a file address pinned to a full commit: owner/repo/commit/path.
var pinned = regexp.MustCompile(`^https://raw\.githubusercontent\.com/([^/]+/[^/]+)/([0-9a-f]{40})/.+`)

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestFamilyPackagesListed(t *testing.T) {
	found, _ := filepath.Glob("../*/manifest.json")
	var dirs, listed []string
	for _, m := range found {
		dirs = append(dirs, filepath.Base(filepath.Dir(m)))
	}
	for _, p := range packages {
		listed = append(listed, p.dir)
	}
	if !slices.Equal(dirs, listed) {
		t.Errorf("directories with manifest.json %v, packages listed in the test %v", dirs, listed)
	}
}

// TestManifest: every file of a family directory has an entry in the manifest, every entry has a file with that
// sum, the address is pinned to a commit, and the bytes embedded in the program are those of the manifest.
// REQ: FILE-001, FILE-003
func TestManifest(t *testing.T) {
	for _, p := range packages {
		b, err := os.ReadFile(filepath.Join("..", p.dir, "manifest.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m manifest
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", p.dir, err)
		}
		sums := map[string]string{}
		for _, f := range m.Files {
			if !pinned.MatchString(f.URL) {
				t.Errorf("%s/%s: address not pinned to a commit: %s", p.dir, f.Name, f.URL)
			}
			if _, dup := sums[f.Name]; dup {
				t.Errorf("%s/%s: listed twice", p.dir, f.Name)
			}
			sums[f.Name] = f.SHA256
			data, err := os.ReadFile(filepath.Join("..", p.dir, f.Name))
			if err != nil {
				t.Errorf("%s: %v", p.dir, err)
			} else if sum(data) != f.SHA256 {
				t.Errorf("%s/%s: SHA-256 %s, manifest %s", p.dir, f.Name, sum(data), f.SHA256)
			}
		}
		entries, _ := os.ReadDir(filepath.Join("..", p.dir))
		for _, e := range entries {
			if n := e.Name(); n != "manifest.json" && !strings.HasSuffix(n, ".go") {
				if _, ok := sums[n]; !ok {
					t.Errorf("%s/%s: file not in the manifest", p.dir, n)
				}
			}
		}
		if _, ok := sums["OFL.txt"]; !ok {
			t.Errorf("%s: OFL.txt not in the manifest", p.dir)
		}
		for _, fam := range p.families {
			for _, face := range fam.Faces {
				want, ok := sums[face.FileName]
				if !ok {
					t.Errorf("%s: %s not in the manifest", fam.Name, face.FileName)
				} else if sum(face.Data) != want {
					t.Errorf("%s: embedded %s differs from the manifest", fam.Name, face.FileName)
				}
				// The family's Source is the repository and commit the face file comes from.
				for _, f := range m.Files {
					if f.Name == face.FileName {
						mm := pinned.FindStringSubmatch(f.URL)
						if mm == nil || fam.Source != "https://github.com/"+mm[1]+"@"+mm[2] {
							t.Errorf("%s: Source %q does not match %s", fam.Name, fam.Source, f.URL)
						}
					}
				}
			}
		}
	}
}

// TestLicenses: every family carries the full text of its OFL.txt, and NOTICE names the family and its
// autorskich.
// REQ: FILE-004
func TestLicenses(t *testing.T) {
	raw, err := os.ReadFile("../NOTICE")
	if err != nil {
		t.Fatal(err)
	}
	notice := strings.Join(strings.Fields(string(raw)), " ") // NOTICE lines may break anywhere
	for _, p := range packages {
		ofl, err := os.ReadFile(filepath.Join("..", p.dir, "OFL.txt"))
		if err != nil {
			t.Fatal(err)
		}
		copyright, _, _ := strings.Cut(string(ofl), "\n")
		for _, fam := range p.families {
			if fam.License != string(ofl) {
				t.Errorf("%s: License is not the text of %s/OFL.txt", fam.Name, p.dir)
			}
			if !strings.HasPrefix(copyright, "Copyright") || !strings.Contains(fam.License, "SIL Open Font License, Version 1.1") {
				t.Errorf("%s: OFL.txt does not start with a copyright notice or is not OFL 1.1", fam.Name)
			}
			if !strings.Contains(notice, fam.Name+" (") {
				t.Errorf("NOTICE does not list %q", fam.Name)
			}
		}
		if !strings.Contains(notice, strings.Join(strings.Fields(copyright), " ")) {
			t.Errorf("NOTICE lacks the copyright notice of %s: %q", p.dir, copyright)
		}
	}
}

// TestStaticFaces: every file is a static TrueType/OpenType font (no fvar), and the weight and style given in
// the package agree with the file's OS/2 table.
// REQ: FILE-005
func TestStaticFaces(t *testing.T) {
	for _, p := range packages {
		for _, fam := range p.families {
			if len(fam.Faces) == 0 {
				t.Errorf("%s: no faces", fam.Name)
			}
			for _, face := range fam.Faces {
				w, italic, variable, err := fonts.Inspect(face.Data)
				switch {
				case err != nil:
					t.Errorf("%s: %v", face.FileName, err)
				case variable:
					t.Errorf("%s: variable font (fvar)", face.FileName)
				case w != face.Weight || italic != (face.Style == fonts.Italic):
					t.Errorf("%s: OS/2 says weight %d italic %v, package says %d %v", face.FileName, w, italic, face.Weight, face.Style)
				}
			}
		}
	}
}

// TestCoverage: every face covers the sets declared by its family; every family declares at least Polish,
// and Noto Sans and Encode Sans also Punctuation and Currency (ADR 0001, K2).
// REQ: CMAP-004, CMAP-005
func TestCoverage(t *testing.T) {
	required := map[string][]fonts.CharSet{
		"Noto Sans":                  {fonts.Polish, fonts.Punctuation, fonts.Currency},
		"Encode Sans":                {fonts.Polish, fonts.Punctuation, fonts.Currency},
		"Encode Sans Semi Condensed": {fonts.Polish, fonts.Punctuation, fonts.Currency},
		"Encode Sans Condensed":      {fonts.Polish, fonts.Punctuation, fonts.Currency},
	}
	names := func(sets []fonts.CharSet) (n []string) {
		for _, s := range sets {
			n = append(n, s.Name)
		}
		return n
	}
	for _, p := range packages {
		for _, fam := range p.families {
			declared := names(fam.CharSets)
			for _, want := range append([]fonts.CharSet{fonts.Polish}, required[fam.Name]...) {
				if !slices.Contains(declared, want.Name) {
					t.Errorf("%s does not declare %s", fam.Name, want.Name)
				}
			}
			for _, face := range fam.Faces {
				for _, set := range fam.CharSets {
					missing, err := fonts.Covers(face, set.Runes())
					if err != nil {
						t.Errorf("%s: %v", face.FileName, err)
					} else if len(missing) > 0 {
						t.Errorf("%s lacks %d characters of %s: %q", face.FileName, len(missing), set.Name, string(missing))
					}
				}
			}
			t.Logf("%s: %d faces cover %v", fam.Name, len(fam.Faces), declared)
		}
	}
}

// TestErrorCatalog: the error codes in the code and in docs/errors.md are the same set.
// REQ: API-004
func TestErrorCatalog(t *testing.T) {
	b, err := os.ReadFile("../docs/errors.md")
	if err != nil {
		t.Fatal(err)
	}
	var documented []string
	for _, m := range regexp.MustCompile("(?m)^\\| `([A-Z0-9_]+)` \\|").FindAllStringSubmatch(string(b), -1) {
		documented = append(documented, m[1])
	}
	code := slices.Clone(fonts.Codes)
	slices.Sort(code)
	slices.Sort(documented)
	if !slices.Equal(code, documented) {
		t.Errorf("codes in the package %v, in docs/errors.md %v", code, documented)
	}
}
