// Package web bettet das gebaute Frontend (web/dist) ins Go-Binary ein.
//
// Der Build-Prozess (make build / Docker) erzeugt web/dist via Vite. Für
// `go test`/`go build` ohne Node liegt ein minimaler Platzhalter in
// web/dist/index.html (eingecheckt), damit go:embed immer funktioniert.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// FS gibt das eingebettete Frontend zurück (Wurzel = Inhalt von dist/).
func FS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		// kann bei gültigem embed-Pfad nie auftreten
		panic(err)
	}
	return sub
}
