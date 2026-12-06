package fontserver_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/polestorm/gofontsgo/fonts"
	"github.com/polestorm/gofontsgo/fonts/fontserver"
	"github.com/polestorm/gofontsgo/jetbrainsmono"
)

// family to prawdziwy krój TrueType i sztuczny „OpenType” (serwer nie czyta pliku, tylko rozpoznaje typ).
var family = fonts.Family{Name: "Test", Faces: []fonts.Face{
	jetbrainsmono.Family.Faces[0],
	{Weight: 700, Style: fonts.Italic, FileName: "Test-BoldItalic.otf", Data: []byte("OTTO and the rest of a font")},
}}

var url = regexp.MustCompile(`src:url\("([^"]*)"\) format\("(truetype|opentype)"\)`)

// REQ: USE-002, USE-003
func TestHandlerAndCSS(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/fonts/", http.StripPrefix("/fonts/", fontserver.Handler(family)))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	get := func(method, path string, header ...string) *http.Response {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	css := fontserver.CSS("/fonts/", family)
	srcs := url.FindAllStringSubmatch(css, -1)
	if len(srcs) != 2 || css != fontserver.CSS("/fonts/", family) {
		t.Fatalf("CSS:\n%s", css)
	}
	types := []string{"font/ttf", "font/otf"}
	formats := []string{"truetype", "opentype"}
	for i, s := range srcs {
		path := s[1]
		if !regexp.MustCompile(`^/fonts/[\w-]+\.[0-9a-f]{16}\.(ttf|otf)$`).MatchString(path) || s[2] != formats[i] {
			t.Errorf("rule %d: URL %q format %q", i, path, s[2])
		}
		resp := get("GET", path)
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 || !bytes.Equal(body, family.Faces[i].Data) {
			t.Errorf("GET %s: %d, %d bytes", path, resp.StatusCode, len(body))
		}
		h := resp.Header
		if h.Get("Content-Type") != types[i] || h.Get("Cache-Control") != "public, max-age=31536000, immutable" ||
			h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Last-Modified") != "" || h.Get("ETag") == "" {
			t.Errorf("GET %s: headers %v", path, h)
		}
		if resp := get("GET", path, "If-None-Match", h.Get("ETag")); resp.StatusCode != http.StatusNotModified {
			t.Errorf("If-None-Match: %d", resp.StatusCode)
		}
		if resp := get("HEAD", path); resp.StatusCode != 200 || resp.ContentLength != int64(len(family.Faces[i].Data)) {
			t.Errorf("HEAD %s: %d, length %d", path, resp.StatusCode, resp.ContentLength)
		}
		if resp := get("GET", path, "Range", "bytes=0-3"); resp.StatusCode != http.StatusPartialContent {
			t.Errorf("Range: %d", resp.StatusCode)
		}
		if resp := get("POST", path); resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "GET, HEAD" {
			t.Errorf("POST: %d", resp.StatusCode)
		}
	}
	for _, path := range []string{"/fonts/JetBrainsMono-Regular.ttf", "/fonts/", "/fonts/JetBrainsMono-Regular.0000000000000000.ttf"} {
		if resp := get("GET", path); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: %d, want 404", path, resp.StatusCode)
		}
	}
	// Inna treść, inna nazwa: pamięć podręczna przeglądarki nie poda starego pliku.
	changed := family.Faces[1]
	changed.Data = []byte("OTTO changed")
	if fontserver.Name(changed) == fontserver.Name(family.Faces[1]) {
		t.Error("Name does not change with the content")
	}
}
