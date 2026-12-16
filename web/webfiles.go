package webfiles

import (
	"embed"
	"io/fs"
)

var (
	//go:embed template
	templateFS embed.FS

	//go:embed static
	staticFS embed.FS
)

func GetTemplateFS() fs.FS {
	fs, err := fs.Sub(templateFS, "template")

	if err != nil {
		panic(err)
	}

	return fs
}

func GetStaticFS() fs.FS {
	fs, err := fs.Sub(staticFS, "static")

	if err != nil {
		panic(err)
	}

	return fs
}
