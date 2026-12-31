package httpapi

import (
	"errors"
	"net/http"

	"github.com/steuerlexi/pactvault/internal/core"
)

// handleContractDuplicates listet andere aktive Verträge, die mindestens ein
// Attribut mit dem angegeben Contract teilen (REQ-095, z. B. doppelter
// Versicherungsschutz). Die Matching-Regel liegt pure in core
// (FindDuplicateAttributes) — der Handler ist dünn (REQ-090).
//
// GET /api/contracts/{id}/duplicates
func (s *Server) handleContractDuplicates(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	target, err := s.deps.Contracts.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "abruf fehlgeschlagen")
		return
	}
	all, err := s.deps.Contracts.List(r.Context(), core.Filter{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "abruf fehlgeschlagen")
		return
	}
	matches := core.FindDuplicateAttributes(target, all)
	writeJSON(w, http.StatusOK, map[string]any{"matches": matches})
}

// handleDuplicateGroups listet alle aktiven Verträge, die Attribute teilen,
// gruppiert nach Attribut (REQ-108) — z. B. doppelter Versicherungsschutz
// über alle Verträge hinweg. Die Matching- und Gruppierungsregel liegt pure
// in core (FindDuplicateGroups) — der Handler ist dünn (REQ-090).
//
// GET /api/duplicates
func (s *Server) handleDuplicateGroups(w http.ResponseWriter, r *http.Request) {
	all, err := s.deps.Contracts.List(r.Context(), core.Filter{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "abruf fehlgeschlagen")
		return
	}
	groups := core.FindDuplicateGroups(all)
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}
