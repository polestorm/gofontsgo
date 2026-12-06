// Package fontserver serves the fonts of this module over HTTP from the program itself, with CSS that points
// at them. A page served this way stays small, the browser downloads each font once and keeps it, and the
// rules satisfy a Content-Security-Policy of default-src 'self'. It is a package of its own so that programs
// which only make PDF do not carry net/http.
//
//	mux.Handle("/fonts/", http.StripPrefix("/fonts/", fontserver.Handler(notosans.Family)))
//	css := fontserver.CSS("/fonts/", notosans.Family) // put it in a <style> element or serve it as a file
package fontserver

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/polestorm/gofontsgo/fonts"
)

// CSS returns @font-face rules for every face of the families with the fonts as URLs under prefix (for
// example "/fonts/"): the same URLs that Handler serves when it is mounted at that prefix.
func CSS(prefix string, families ...fonts.Family) string {
	return fonts.CSS(func(face fonts.Face) string { return prefix + Name(face) }, families...)
}

// Name returns the name under which Handler serves a face: the file name with a hash of the content before the
// extension, e.g. "NotoSans-Regular.3f9a0c1d2e4b5a6c.ttf". The name changes when the content changes.
func Name(face fonts.Face) string {
	name, ext := face.FileName, ""
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		name, ext = name[:i], name[i:]
	}
	return name + "." + contentHash(face.Data) + ext
}

// Handler returns an HTTP handler that serves every face of the families under its Name. Because the name
// changes with the content, responses can be cached for a year (Cache-Control: public, max-age=31536000,
// immutable). The handler answers GET and HEAD (with ETag, If-None-Match and Range); other methods get 405 and
// unknown names 404. It expects the path without the mount prefix, as http.StripPrefix leaves it.
func Handler(families ...fonts.Family) http.Handler {
	files := map[string]servedFile{}
	for _, fam := range families {
		for _, face := range fam.Faces {
			mime, _ := fonts.FileType(face.Data)
			files[Name(face)] = servedFile{data: face.Data, mime: mime, etag: `"` + contentHash(face.Data) + `"`}
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		f, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", f.mime)
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
		h.Set("ETag", f.etag)
		h.Set("X-Content-Type-Options", "nosniff")
		// Bez czasu modyfikacji: o świeżości decyduje ETag; ServeContent obsługuje If-None-Match, Range i HEAD.
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(f.data))
	})
}

type servedFile struct {
	data       []byte
	mime, etag string
}

func contentHash(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:8])
}
