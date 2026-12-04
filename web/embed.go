package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var content embed.FS

func Static() (fs.FS, error) {
	return fs.Sub(content, "static")
}
