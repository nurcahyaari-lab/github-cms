// Package web holds the built admin UI.
package web

import (
	"embed"
	"io/fs"
)

// Built by `make admin-build` (or the Dockerfile).
//
//go:embed all:admin/dist
var dist embed.FS

// Admin returns the admin UI files.
func Admin() fs.FS {
	sub, _ := fs.Sub(dist, "admin/dist")
	return sub
}
