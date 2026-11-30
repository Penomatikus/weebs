//go:build !frontend

// Package web holds the SvelteKit frontend. Building with -tags frontend
// embeds web/build into the binary; without it, the server serves /api only
// and the frontend runs on the Vite dev server.
package web

import "io/fs"

// Frontend returns nil: this binary was built without the frontend.
func Frontend() (fs.FS, error) {
	return nil, nil
}
