// Command upload checks the type of an upload in an HTTP handler with
// magic, and compares the answer with http.DetectContentType.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/xo/magic"
)

// allowed holds the MIME types that the handler accepts.
var allowed = map[string]bool{
	"image/png":       true,
	"image/gif":       true,
	"application/pdf": true,
}

// upload accepts the body of a request only when magic names it as an
// allowed type. It reads the first 64 KiB to decide, then reads the rest.
func upload(w http.ResponseWriter, req *http.Request) {
	head, err := io.ReadAll(io.LimitReader(req.Body, 64<<10))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	r, err := magic.Detect(req.Context(), head)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !allowed[r.MIME] {
		http.Error(w, "not allowed: "+r.Description, http.StatusUnsupportedMediaType)
		return
	}
	rest, err := io.Copy(io.Discard, req.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "accepted %s, %d bytes\n", r.MIME, int64(len(head))+rest)
}

func main() {
	bodies := []struct{ name, body string }{
		{"PDF", "%PDF-1.7\n%\xe2\xe3\xcf\xd3\n1 0 obj\n<< /Type /Catalog >>\nendobj\n"},
		{"PNG", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x10\x00\x00\x00\x10\x08\x06\x00\x00\x00"},
		{"ELF", "\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x02\x00\x3e\x00\x01\x00\x00\x00" + strings.Repeat("\x00", 40)},
		{"shell script", "#!/bin/sh\necho hello\n"},
	}
	for _, b := range bodies {
		req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(b.body))
		rec := httptest.NewRecorder()
		upload(rec, req)
		fmt.Printf("%s: %d %s", b.name, rec.Code, rec.Body.String())
		fmt.Printf("  http.DetectContentType says %s\n", http.DetectContentType([]byte(b.body)))
	}
}
