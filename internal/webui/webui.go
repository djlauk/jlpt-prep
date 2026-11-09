// Package webui embeds the production build of the frontend.
//
// The build output (dist/) is created by `npm --prefix web run build` and is
// not committed. Build the frontend before building or testing Go code.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed dist
var dist embed.FS

// FS returns the built frontend with dist/ as root.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a valid constant path; cannot fail.
	}
	return sub
}
