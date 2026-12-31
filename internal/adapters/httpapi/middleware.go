package httpapi

import "net/http"

// requireAuth protects a handler with a session check (REQ-042).
// Akzeptiert das Session-Token entweder als Authorization-Header
// ("Bearer <token>", für die Android-App) oder als Cookie (Web).
// Weder gültig → 401.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			if cookie, err := r.Cookie(SessionCookieName); err == nil {
				token = cookie.Value
			}
		}
		if token == "" || !s.sessions.Valid(token, s.clock.Now()) {
			writeError(w, http.StatusUnauthorized, "nicht authentifiziert")
			return
		}
		next.ServeHTTP(w, r)
	})
}
