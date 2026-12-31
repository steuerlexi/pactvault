package httpapi

import "net/http"

// requireAuth protects a handler with a session check (REQ-042).
// Without a valid session cookie → 401. Login/logout come in B-01.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" || !s.sessions.Valid(cookie.Value, s.clock.Now()) {
			writeError(w, http.StatusUnauthorized, "nicht authentifiziert")
			return
		}
		next.ServeHTTP(w, r)
	})
}
