package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// parseID liest die {id}-Wildcard aus der URL.
func parseID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// handleListContracts liefert die Contract-Liste mit Filtern (REQ-012..014).
func (s *Server) handleListContracts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := core.Filter{Category: q.Get("category"), Status: q.Get("status"), Query: q.Get("q")}
	list, err := s.deps.Contracts.List(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Liste fehlgeschlagen")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleGetContract liefert einen einzelnen Contract (REQ-002).
func (s *Server) handleGetContract(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	c, err := s.deps.Contracts.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "abruf fehlgeschlagen")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// contractRequest ist das JSON-Eingabeformat für POST/PUT (REQ-023, REQ-025,
// REQ-093: optional attributes; REQ-105: optional notice_months).
type contractRequest struct {
	Name         string           `json:"name"`
	Category     string           `json:"category"`
	Provider     string           `json:"provider"`
	Cost         float64          `json:"cost"`
	Cycle        string           `json:"cycle"`
	NextPayment  *string          `json:"next_payment"`
	NoticeMonths int              `json:"notice_months"`
	Logo         string           `json:"logo"`
	URL          string           `json:"url"`
	Details      string           `json:"details"`
	Status       string           `json:"status"`
	Attributes   []core.Attribute `json:"attributes"`
}

// parseNextPayment konvertiert ein ISO-Datum in *time.Time (nil/leer → nil).
func parseNextPayment(s *string) (*time.Time, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// toCore mappt die Request-Daten auf ein core.Contract.
func (req contractRequest) toCore() (core.Contract, error) {
	np, err := parseNextPayment(req.NextPayment)
	if err != nil {
		return core.Contract{}, err
	}
	attrs := req.Attributes
	if attrs == nil {
		attrs = []core.Attribute{} // Default [] statt null (REQ-093)
	}
	return core.Contract{
		Name:         req.Name,
		Category:     req.Category,
		Provider:     req.Provider,
		Cost:         req.Cost,
		Cycle:        core.Cycle(req.Cycle),
		NextPayment:  np,
		NoticeMonths: req.NoticeMonths,
		Logo:         req.Logo,
		URL:          req.URL,
		Details:      req.Details,
		Status:       core.Status(req.Status),
		Attributes:   attrs,
	}, nil
}

// handleCreateContract legt einen Contract an (REQ-001).
func (s *Server) handleCreateContract(w http.ResponseWriter, r *http.Request) {
	var req contractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Anfrage")
		return
	}
	c, err := req.toCore()
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültiges Datum (erwartet YYYY-MM-DD)")
		return
	}
	// Geschäftsentscheidung liegt in core (REQ-008) — Adapter entscheidet nicht.
	if err := core.Validate(c); err != nil {
		writeCoreError(w, err)
		return
	}
	created, err := s.deps.Contracts.Create(r.Context(), c)
	if err != nil {
		writeCoreError(w, err)
		return
	}
	s.triggerCalendarSync() // Best Effort, async (REQ-113)
	writeJSON(w, http.StatusCreated, created)
}

// handleUpdateContract ersetzt einen Contract (REQ-002).
func (s *Server) handleUpdateContract(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	var req contractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültige Anfrage")
		return
	}
	c, err := req.toCore()
	if err != nil {
		writeError(w, http.StatusBadRequest, "ungültiges Datum (erwartet YYYY-MM-DD)")
		return
	}
	c.ID = id
	if err := core.Validate(c); err != nil {
		writeCoreError(w, err)
		return
	}
	updated, err := s.deps.Contracts.Update(r.Context(), c)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "nicht gefunden")
			return
		}
		writeCoreError(w, err)
		return
	}
	s.triggerCalendarSync() // Best Effort, async (REQ-113)
	writeJSON(w, http.StatusOK, updated)
}

// handleDeleteContract entfernt einen Contract (REQ-002).
func (s *Server) handleDeleteContract(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "ungültige ID")
		return
	}
	if err := s.deps.Contracts.Delete(r.Context(), id); err != nil {
		if errors.Is(err, core.ErrNotFound) {
			writeError(w, http.StatusNotFound, "nicht gefunden")
			return
		}
		writeError(w, http.StatusInternalServerError, "löschen fehlgeschlagen")
		return
	}
	s.triggerCalendarSync()             // Best Effort, async (REQ-113)
	w.WriteHeader(http.StatusNoContent) // design §6: DELETE → 204, kein Body
}

// writeCoreError mappt core-Fehler auf HTTP-Status.
func writeCoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, core.ErrNotFound):
		writeError(w, http.StatusNotFound, "nicht gefunden")
	case isValidationError(err):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "interner Fehler")
	}
}

// isValidationError meldet, ob err ein Validierungsfehler aus core ist.
func isValidationError(err error) bool {
	for _, target := range []error{
		core.ErrNameRequired, core.ErrCategoryRequired,
		core.ErrCostPositive, core.ErrInvalidCycle, core.ErrInvalidStatus,
		core.ErrNoticeMonthsRange,
		core.ErrAttrTooMany, core.ErrAttrKeyRequired, core.ErrAttrKeyTooLong,
		core.ErrAttrValueRequired, core.ErrAttrValueTooLong, core.ErrAttrInvalidType,
		core.ErrAttrInvalidNumber, core.ErrAttrInvalidDate, core.ErrAttrDuplicateKey,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
