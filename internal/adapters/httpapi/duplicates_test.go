package httpapi

import (
	"net/http"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
)

// TestDuplicateGroupsEndpoint prüft REQ-108: GET /api/duplicates gruppiert
// alle aktiven Verträge nach geteilten Attributen.
func TestDuplicateGroupsEndpoint(t *testing.T) {
	srv, repo, cookie := testServer(t)

	// Ohne Session → 401.
	rec := do(t, srv, nil, "GET", "/api/duplicates", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ohne Session: erwartet 401, bekam %d", rec.Code)
	}

	// Leerer Bestand → {"groups": []} (nicht null).
	rec = do(t, srv, cookie, "GET", "/api/duplicates", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	out := struct {
		Groups []core.AttributeMatch `json:"groups"`
	}{}
	mustDecode(t, rec, &out)
	if out.Groups == nil {
		t.Error("groups sollte leeres array sein, nicht null")
	}

	// Zwei aktive mit gleichem Attribut + eine gekündigte (ausgeschlossen)
	// → eine Gruppe mit zwei Contracts.
	repo.Seed(core.Contract{
		Name: "Hausrat A", Category: "Versicherung", Cost: 30, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "Versicherungsschutz", Type: core.AttrTypeText, Value: "Haftpflicht"}},
	})
	repo.Seed(core.Contract{
		Name: "Hausrat B", Category: "Versicherung", Cost: 25, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "versicherungsschutz", Type: core.AttrTypeText, Value: "haftpflicht"}},
	})
	repo.Seed(core.Contract{
		Name: "Gekündigt", Category: "Versicherung", Cost: 20, Cycle: core.CycleMonthly, Status: core.StatusCancelled,
		Attributes: []core.Attribute{{Key: "Versicherungsschutz", Type: core.AttrTypeText, Value: "Haftpflicht"}},
	})

	rec = do(t, srv, cookie, "GET", "/api/duplicates", "")
	out = struct {
		Groups []core.AttributeMatch `json:"groups"`
	}{}
	mustDecode(t, rec, &out)
	if len(out.Groups) != 1 {
		t.Fatalf("erwartet 1 gruppe, bekam %d: %+v", len(out.Groups), out.Groups)
	}
	if len(out.Groups[0].Contracts) != 2 {
		t.Errorf("erwartet 2 contracts (nur aktive), bekam %d: %+v",
			len(out.Groups[0].Contracts), out.Groups[0].Contracts)
	}

	// Wire-Format: Keys klein geschrieben (attribute/contracts), wie beim
	// Pro-Vertrag-Endpoint.
	raw := struct {
		Groups []map[string]any `json:"groups"`
	}{}
	mustDecode(t, do(t, srv, cookie, "GET", "/api/duplicates", ""), &raw)
	if _, ok := raw.Groups[0]["attribute"]; !ok {
		t.Errorf("wire-key 'attribute' fehlt, keys: %v", raw.Groups[0])
	}
	if _, ok := raw.Groups[0]["contracts"]; !ok {
		t.Errorf("wire-key 'contracts' fehlt, keys: %v", raw.Groups[0])
	}
}
