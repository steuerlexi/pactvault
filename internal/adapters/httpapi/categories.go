package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/steuerlexi/pactpilot/internal/core"
)

// handleListCategories liefert Defaults + benutzerdefinierte Kategorien
// (REQ-010, REQ-011), dedupliziert und sortiert.
func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	var custom []core.Category
	if s.deps.Categories != nil {
		var err error
		custom, err = s.deps.Categories.List(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "kategorien fehlgeschlagen")
			return
		}
	}
	writeJSON(w, http.StatusOK, core.MergeCategories(core.DefaultCategories(), custom))
}

// categoryRequest ist das JSON-Eingabeformat für POST /api/categories.
type categoryRequest struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

// handleCreateCategory legt eine benutzerdefinierte Kategorie an (REQ-011).
func (s *Server) handleCreateCategory(w http.ResponseWriter, r *http.Request) {
	if s.deps.Categories == nil {
		writeError(w, http.StatusServiceUnavailable, "kategorien nicht verfügbar")
		return
	}
	var req categoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Anfrage")
		return
	}
	c := core.Category{Name: req.Name, Icon: req.Icon, Color: req.Color}
	// Geschäftsentscheidung liegt in core.
	if err := core.ValidateCategory(c); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.deps.Categories.Upsert(r.Context(), c); err != nil {
		writeError(w, http.StatusInternalServerError, "kategorie fehlgeschlagen")
		return
	}
	writeJSON(w, http.StatusCreated, c)
}
