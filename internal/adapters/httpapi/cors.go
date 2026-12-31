package httpapi

import "net/http"

// corsMiddleware erlaubt Cross-Origin-Requests mit Cookies.
//
// Hintergrund: Die Android-App (Capacitor/WebView) läuft auf einem anderen
// Origin (capacitor://localhost) als der Server. Ohne CORS-Headers sendet
// der Browser/WebView Session-Cookies und Authorization-Header nicht mit.
//
// Da PactVault eine selbst-gehostete Single-User-App ist (ein Passwort,
// keine benutzerspezifischen Daten), ist das Spiegeln des request-Origin
// vertretbar — es gibt keinen anderen Client, dessen Origin vertrauenswürdiger
// wäre. Access-Control-Allow-Origin kann dabei nie "*" sein, solange
// Allow-Credentials true ist.
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			// Authorization ist Pflicht: die Android-App sendet das Session-Token
			// als Bearer-Header (WebView kann Cross-Origin-Cookies nicht senden).
			// Fehlt der Header hier, scheitert der CORS-Preflight nach dem Login.
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Vary", "Origin")
		}

		// Preflight-Requests direkt beantworten.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
