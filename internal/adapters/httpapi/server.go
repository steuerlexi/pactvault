// Package httpapi builds the HTTP server (routing, JSON, middleware).
// Routing uses only net/http (Go ≥1.22 ServeMux with method patterns).
package httpapi

import (
	"net/http"

	"github.com/steuerlexi/pactpilot/internal/adapters/config"
	"github.com/steuerlexi/pactpilot/internal/core"
)

// SessionCookieName is the name of the session cookie (REQ-041).
const SessionCookieName = "pactpilot_session"

// Server bundles dependencies and builds the route handler.
type Server struct {
	cfg      config.Config
	sessions core.SessionStore
	clock    core.Clock
}

// New creates a server. Repos and notifiers follow in B-02/D-03.
func New(cfg config.Config, sessions core.SessionStore, clock core.Clock) *Server {
	return &Server{cfg: cfg, sessions: sessions, clock: clock}
}

// Handler returns the complete HTTP handler (routes + middleware).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Public (no auth)
	mux.HandleFunc("GET /healthz", s.handleHealth)

	// Protected routes follow in B-02+ (CRUD, stats, import/export),
	// wrapped with s.requireAuth(...).

	return mux
}

// handleHealth answers with 200 (REQ-082).
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
