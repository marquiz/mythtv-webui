// Package web embeds the built SPA.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// SPA returns the built SPA, or nil if it was not built before compiling.
func SPA() fs.FS {
	spa, err := fs.Sub(dist, "dist/spa")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(spa, "index.html"); err != nil {
		return nil
	}
	return spa
}
