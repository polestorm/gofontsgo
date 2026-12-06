// Command fetchfonts downloads every file listed in the manifests of the font families (<family>/manifest.json)
// from its pinned upstream address and checks its SHA-256 against the manifest and against the file kept in
// the repository. With -write it stores a file that is missing (only after the sum matches).
//
//	cd tools/fetchfonts && go run . -root ../..
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Manifest is the content of <family>/manifest.json.
type Manifest struct {
	Files []File `json:"files"`
}

// File is one file of a family: its name in the family directory, its pinned upstream address and SHA-256.
type File struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

func main() {
	root := flag.String("root", "../..", "repository root")
	write := flag.Bool("write", false, "store files that are missing in the repository")
	flag.Parse()
	client := &http.Client{Timeout: 2 * time.Minute}
	if err := run(*root, client, *write, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fetchfonts:", err)
		os.Exit(1)
	}
}

// run sprawdza wszystkie manifesty w katalogach pierwszego poziomu pod root; zwraca błąd, gdy choć jeden plik
// się nie zgadza, ale sprawdza wszystkie, żeby raport był pełny.
func run(root string, client *http.Client, write bool, log io.Writer) error {
	manifests, err := filepath.Glob(filepath.Join(root, "*", "manifest.json"))
	if err != nil {
		return err
	}
	if len(manifests) == 0 {
		return errors.New("no <family>/manifest.json under " + root)
	}
	sort.Strings(manifests)
	var bad int
	for _, mpath := range manifests {
		b, err := os.ReadFile(mpath)
		if err != nil {
			return err
		}
		var m Manifest
		if err := json.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("%s: %v", mpath, err)
		}
		dir := filepath.Dir(mpath)
		for _, f := range m.Files {
			status, err := checkFile(client, dir, f, write)
			if err != nil {
				bad++
				status = "ERROR " + err.Error()
			}
			fmt.Fprintf(log, "%s/%s: %s\n", filepath.Base(dir), f.Name, status)
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d file(s) do not match their manifest", bad)
	}
	return nil
}

func checkFile(client *http.Client, dir string, f File, write bool) (string, error) {
	if f.Name == "" || f.Name != filepath.Base(f.Name) {
		return "", fmt.Errorf("bad file name %q", f.Name)
	}
	req, err := http.NewRequest(http.MethodGet, f.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gofontsgo-fetchfonts")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: HTTP %s", f.URL, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return "", err
	}
	if got := sum(data); got != f.SHA256 {
		return "", fmt.Errorf("downloaded SHA-256 %s, manifest %s", got, f.SHA256)
	}
	path := filepath.Join(dir, f.Name)
	local, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist) && write:
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return "", err
		}
		return "ok, written", nil
	case err != nil:
		return "", err
	case sum(local) != f.SHA256:
		return "", fmt.Errorf("file in the repository has SHA-256 %s, manifest %s", sum(local), f.SHA256)
	}
	return "ok", nil
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
