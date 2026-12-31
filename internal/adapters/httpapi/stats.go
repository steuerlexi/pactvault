package httpapi

import (
	"net/http"
	"strconv"

	"github.com/steuerlexi/pactvault/internal/core"
)

// defaultForecastMonths ist die Zahl der Prognose-Monate (REQ-062, design §9).
const defaultForecastMonths = 6

// statsResponse ist das JSON-Ergebnis von GET /api/stats (design §9).
type statsResponse struct {
	MonthlyTotal float64            `json:"monthly_total"`
	ByCategory   []categoryStatOut  `json:"by_category"`
	Forecast     []core.MonthBucket `json:"forecast"`
}

// categoryStatOut ist eine Kategorie-Aufschlüsselung mit Icon/Farbe.
type categoryStatOut struct {
	Category string  `json:"category"`
	Monthly  float64 `json:"monthly"`
	Icon     string  `json:"icon"`
	Color    string  `json:"color"`
}

// handleStats liefert Monats-Gesamtkosten, Kategorie-Aufschlüsselung und
// Zahlungsprognose (REQ-060..062, design §9).
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if s.deps.Contracts == nil {
		writeError(w, http.StatusServiceUnavailable, "verträge nicht verfügbar")
		return
	}
	contracts, err := s.deps.Contracts.List(r.Context(), core.Filter{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "statistik fehlgeschlagen")
		return
	}

	months := forecastMonths(r)
	now := s.clock.Now()

	resp := statsResponse{
		MonthlyTotal: core.MonthlyTotal(contracts),
		ByCategory:   s.categoryStats(r, contracts),
		Forecast:     core.PaymentForecast(contracts, now, months),
	}
	writeJSON(w, http.StatusOK, resp)
}

// forecastMonths liest ?months= (Default 6, clamp 1..36).
func forecastMonths(r *http.Request) int {
	v := r.URL.Query().Get("months")
	if v == "" {
		return defaultForecastMonths
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return defaultForecastMonths
	}
	if n > 36 {
		return 36
	}
	return n
}

// categoryStats berechnet die Kategorie-Aufschlüsselung und ergänzt Icon/Farbe
// aus den bekannten (gemergten) Kategorien.
func (s *Server) categoryStats(r *http.Request, contracts []core.Contract) []categoryStatOut {
	breakdown := core.CategoryBreakdown(contracts)

	// Icon/Farbe-Lookup aus Defaults + Custom-Kategorien bauen.
	lookup := map[string]core.Category{}
	for _, c := range core.DefaultCategories() {
		lookup[c.Name] = c
	}
	if s.deps.Categories != nil {
		if custom, err := s.deps.Categories.List(r.Context()); err == nil {
			for _, c := range custom {
				if _, exists := lookup[c.Name]; !exists {
					lookup[c.Name] = c
				}
			}
		}
	}

	out := make([]categoryStatOut, 0, len(breakdown))
	for _, b := range breakdown {
		stat := categoryStatOut{Category: b.Category, Monthly: b.Monthly}
		if cat, ok := lookup[b.Category]; ok {
			stat.Icon = cat.Icon
			stat.Color = cat.Color
		}
		out = append(out, stat)
	}
	return out
}
