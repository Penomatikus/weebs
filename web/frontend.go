//go:build frontend

package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS

// Frontend returns the built SvelteKit app. Run `npm run build` in web/ first.
func Frontend() (fs.FS, error) {
	return fs.Sub(build, "build")
}
