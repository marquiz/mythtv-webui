package server

import (
	"io/fs"
	"net/http"
	"strings"
)

// SPAHandler serves the built SPA. Vite's hashed files under /assets/ never
// change, so they are cached for a year; everything else is revalidated.
// If spa is nil (not built), it serves a hint instead.
func SPAHandler(spa fs.FS) http.Handler {
	if spa == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "The SPA is not built into this binary: run `make build`.", http.StatusNotFound)
		})
	}
	files := http.FileServerFS(spa)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
