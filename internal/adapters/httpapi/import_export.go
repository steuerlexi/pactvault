package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// handleExportCSV liefert alle Verträge als CSV-Download.
// GET /api/contracts/export.csv
func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	if s.deps.Contracts == nil {
		writeError(w, http.StatusServiceUnavailable, "verträge nicht verfügbar")
		return
	}

	contracts, err := s.deps.Contracts.List(r.Context(), core.Filter{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "verträge konnten nicht geladen werden")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"pactvault-export.csv\"")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Header
	_ = writer.Write([]string{
		"name", "category", "provider", "cost", "cycle",
		"next_payment", "logo", "url", "details", "status",
	})

	// Daten
	for _, c := range contracts {
		nextPayment := ""
		if c.NextPayment != nil {
			nextPayment = c.NextPayment.Format("2006-01-02")
		}
		_ = writer.Write([]string{
			c.Name,
			c.Category,
			c.Provider,
			strconv.FormatFloat(c.Cost, 'f', 2, 64),
			string(c.Cycle),
			nextPayment,
			c.Logo,
			c.URL,
			c.Details,
			string(c.Status),
		})
	}
}

// handleExportJSON liefert alle Verträge als JSON-Download.
// GET /api/contracts/export.json
func (s *Server) handleExportJSON(w http.ResponseWriter, r *http.Request) {
	if s.deps.Contracts == nil {
		writeError(w, http.StatusServiceUnavailable, "verträge nicht verfügbar")
		return
	}

	contracts, err := s.deps.Contracts.List(r.Context(), core.Filter{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "verträge konnten nicht geladen werden")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"pactvault-export.json\"")

	_ = json.NewEncoder(w).Encode(contracts)
}

// importRequest ist der Body für POST /api/contracts/import.
type importRequest struct {
	Format    string            `json:"format"`              // "csv" oder "json"
	Content   string            `json:"content"`             // CSV oder JSON als String
	Mode      string            `json:"mode"`                // "merge" (überschreiben bei gleicher ID) oder "skip"
	Contracts []json.RawMessage `json:"contracts,omitempty"` // für JSON-Import
}

// handleImport importiert Verträge aus CSV oder JSON.
// POST /api/contracts/import
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	if s.deps.Contracts == nil {
		writeError(w, http.StatusServiceUnavailable, "verträge nicht verfügbar")
		return
	}

	var req importRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ungültiger request: "+err.Error())
		return
	}

	var contracts []core.Contract

	switch req.Format {
	case "json":
		if len(req.Contracts) == 0 {
			writeError(w, http.StatusBadRequest, "keine verträge übergeben")
			return
		}
		for _, raw := range req.Contracts {
			var c core.Contract
			if err := json.Unmarshal(raw, &c); err != nil {
				writeError(w, http.StatusBadRequest, "ungültiges json: "+err.Error())
				return
			}
			contracts = append(contracts, c)
		}

	case "csv":
		parsed, err := parseCSV(req.Content)
		if err != nil {
			writeError(w, http.StatusBadRequest, "csv-fehler: "+err.Error())
			return
		}
		contracts = parsed

	default:
		writeError(w, http.StatusBadRequest, "ungültiges format: "+req.Format)
		return
	}

	imported := 0
	skipped := 0

	for _, c := range contracts {
		// Validierung
		if err := core.Validate(c); err != nil {
			skipped++
			continue
		}

		// ID zurücksetzen (neue IDs generieren)
		c.ID = 0
		c.CreatedAt = time.Now()
		c.UpdatedAt = time.Now()

		// In DB schreiben
		_, err := s.deps.Contracts.Create(r.Context(), c)
		if err != nil {
			skipped++
			continue
		}
		imported++
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"imported": imported,
		"skipped":  skipped,
		"total":    len(contracts),
	})
}

// parseCSV parst CSV-String in []core.Contract.
func parseCSV(content string) ([]core.Contract, error) {
	reader := csv.NewReader(strings.NewReader(content))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, nil // leer oder nur Header
	}

	// Header erwartet: name,category,provider,cost,cycle,next_payment,logo,url,details,status
	header := records[0]
	colIndex := make(map[string]int)
	for i, col := range header {
		colIndex[strings.ToLower(strings.TrimSpace(col))] = i
	}

	var contracts []core.Contract

	for _, row := range records[1:] {
		if len(row) < len(header) {
			continue // ungültige zeile
		}

		get := func(col string) string {
			idx, ok := colIndex[col]
			if !ok || idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}

		cost, err := strconv.ParseFloat(get("cost"), 64)
		if err != nil {
			cost = 0
		}

		var nextPayment *time.Time
		if np := get("next_payment"); np != "" {
			t, err := time.Parse("2006-01-02", np)
			if err == nil {
				nextPayment = &t
			}
		}

		contract := core.Contract{
			Name:        get("name"),
			Category:    get("category"),
			Provider:    get("provider"),
			Cost:        cost,
			Cycle:       core.Cycle(get("cycle")),
			NextPayment: nextPayment,
			Logo:        get("logo"),
			URL:         get("url"),
			Details:     get("details"),
			Status:      core.Status(get("status")),
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}
