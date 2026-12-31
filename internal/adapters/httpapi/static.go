package httpapi

import (
	"io/fs"
	"net/http"
	"strings"
)

// handleSPA serviert das eingebettete Frontend. Bekannte Dateien werden
// direkt ausgeliefert, unbekannte Pfade fallen auf index.html zurück
// (SPA-Client-Routing, design §11). API-/Healthz-Pfade, die hier ankommen,
// ergeben 404 als JSON.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	clean := strings.TrimPrefix(r.URL.Path, "/")
	if clean == "" {
		clean = "index.html"
	}
	// API / healthz gehören nie ins SPA.
	if clean == "healthz" || clean == "api" || strings.HasPrefix(clean, "api/") {
		writeError(w, http.StatusNotFound, "nicht gefunden")
		return
	}

	fileServer := http.FileServerFS(s.staticFS)

	// Existiert die Datei → direkt ausliefern.
	if _, err := fs.Stat(s.staticFS, clean); err == nil {
		fileServer.ServeHTTP(w, r)
		return
	}

	// Sonst → SPA-Fallback auf index.html.
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/"
	fileServer.ServeHTTP(w, r2)
}
