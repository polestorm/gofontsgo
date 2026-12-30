package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRun checks the tool against a test server: a matching file passes (and with -write is stored), a file
// with another sum from the server or in the repository makes the tool fail.
// REQ: FILE-002
func TestRun(t *testing.T) {
	content := []byte("font bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "gofontsgo-fetchfonts" {
			http.Error(w, "no user agent", http.StatusBadRequest)
			return
		}
		switch r.URL.Path {
		case "/a.ttf":
			w.Write(content)
		case "/other.ttf":
			w.Write([]byte("other bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	setup := func(t *testing.T, files ...File) string {
		root := t.TempDir()
		dir := filepath.Join(root, "family")
		os.Mkdir(dir, 0o755)
		b, _ := json.Marshal(Manifest{Files: files})
		os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o644)
		return root
	}
	good := File{Name: "a.ttf", URL: srv.URL + "/a.ttf", SHA256: sum(content)}

	root := setup(t, good)
	var log bytes.Buffer
	if err := run(root, srv.Client(), false, &log); err == nil {
		t.Error("missing local file without -write: no error")
	}
	if err := run(root, srv.Client(), true, &log); err != nil {
		t.Fatalf("-write: %v\n%s", err, log.String())
	}
	if b, _ := os.ReadFile(filepath.Join(root, "family", "a.ttf")); !bytes.Equal(b, content) {
		t.Error("-write did not store the file")
	}
	if err := run(root, srv.Client(), false, &log); err != nil {
		t.Errorf("check after -write: %v", err)
	}

	os.WriteFile(filepath.Join(root, "family", "a.ttf"), []byte("changed"), 0o644)
	if err := run(root, srv.Client(), true, &log); err == nil || !strings.Contains(log.String(), "file in the repository") {
		t.Error("changed local file: no error")
	}

	for name, f := range map[string]File{
		"different upstream bytes": {Name: "a.ttf", URL: srv.URL + "/other.ttf", SHA256: sum(content)},
		"HTTP 404":                 {Name: "a.ttf", URL: srv.URL + "/missing.ttf", SHA256: sum(content)},
		"path in name":             {Name: "../a.ttf", URL: srv.URL + "/a.ttf", SHA256: sum(content)},
	} {
		if err := run(setup(t, f), srv.Client(), true, &log); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
