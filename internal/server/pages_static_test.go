package server

import (
	"mime"
	"testing"

	"github.com/zlcwwhq/agora/internal/post"
)

// The pages' own files have their media types whatever the system's table of
// types says, as Windows' says application/javascript, which a browser that
// is told nosniff may refuse to run as a script.
func TestStaticTypes(t *testing.T) {
	for ext, other := range map[string]string{".js": "application/javascript", ".css": "text/plain", ".svg": "text/plain"} {
		was := mime.TypeByExtension(ext)
		if err := mime.AddExtensionType(ext, other); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = mime.AddExtensionType(ext, was) })
	}
	s := serve(t, post.Identity{})
	for file, want := range map[string]string{
		"explore.js":  "text/javascript; charset=utf-8",
		"style.css":   "text/css; charset=utf-8",
		"favicon.svg": "image/svg+xml",
	} {
		if r := s.get("/static/" + file); r.status != 200 || r.header.Get("Content-Type") != want {
			t.Errorf("/static/%s: %d, Content-Type %q; want %q", file, r.status, r.header.Get("Content-Type"), want)
		}
	}
}
