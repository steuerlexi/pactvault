package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
)

func TestContractCreateWithAttributes(t *testing.T) {
	srv, _, cookie := testServer(t)
	body := `{"name":"Hausrat","category":"Versicherung","cost":30,"cycle":"monatlich","status":"active",
		"attributes":[
			{"key":"Versicherungsschutz","type":"text","value":"Hausrat"},
			{"key":"Summe","type":"number","value":"500000"},
			{"key":"Garantie bis","type":"date","value":"2028-06-30"}
		]}`
	rec := do(t, srv, cookie, "POST", "/api/contracts", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if len(c.Attributes) != 3 {
		t.Fatalf("erwartet 3 attribute, bekam %d: %+v", len(c.Attributes), c.Attributes)
	}
	if c.Attributes[0].Key != "Versicherungsschutz" || c.Attributes[0].Type != core.AttrTypeText {
		t.Errorf("attribut 0 falsch: %+v", c.Attributes[0])
	}
}

func TestContractCreateAttributesInvalid(t *testing.T) {
	srv, _, cookie := testServer(t)
	tests := []struct{ name, body string }{
		{"zahl ungültig", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","attributes":[{"key":"k","type":"number","value":"abc"}]}`},
		{"datum ungültig", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","attributes":[{"key":"k","type":"date","value":"teer"}]}`},
		{"typ ungültig", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","attributes":[{"key":"k","type":"bool","value":"wahr"}]}`},
		{"key leer", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","attributes":[{"key":"","type":"text","value":"w"}]}`},
		{"doppel-key", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","attributes":[{"key":"k","type":"text","value":"a"},{"key":"K","type":"text","value":"b"}]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, cookie, "POST", "/api/contracts", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("erwartet 400, bekam %d (%s)", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestContractUpdateAttributes(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{
		Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "alt", Type: core.AttrTypeText, Value: "x"}},
	})

	body := `{"name":"A","category":"Abo","cost":5,"cycle":"monatlich","status":"active",
		"attributes":[{"key":"neu","type":"text","value":"y"}]}`
	rec := do(t, srv, cookie, "PUT", "/api/contracts/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if len(c.Attributes) != 1 || c.Attributes[0].Key != "neu" {
		t.Errorf("attribute nach update falsch: %+v", c.Attributes)
	}
}

func TestContractDuplicates(t *testing.T) {
	srv, repo, cookie := testServer(t)
	a := repo.Seed(core.Contract{
		Name: "Hausrat A", Category: "Versicherung", Cost: 30, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "Versicherungsschutz", Type: core.AttrTypeText, Value: "Hausrat"}},
	})
	b := repo.Seed(core.Contract{
		Name: "Hausrat B", Category: "Versicherung", Cost: 25, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "versicherungsschutz", Type: core.AttrTypeText, Value: "hausrat"}},
	})
	repo.Seed(core.Contract{
		Name: "Gemeldet", Category: "Versicherung", Cost: 20, Cycle: core.CycleMonthly, Status: core.StatusCancelled,
		Attributes: []core.Attribute{{Key: "Versicherungsschutz", Type: core.AttrTypeText, Value: "Hausrat"}},
	})

	rec := do(t, srv, cookie, "GET", "/api/contracts/1/duplicates", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	bodyBytes := rec.Body.Bytes()
	// Wire-Format absichern: Keys müssen kleingeschrieben sein (attribute/contracts),
	// damit das Frontend (m.attribute / m.contracts) funktioniert.
	var raw struct {
		Matches []map[string]any `json:"matches"`
	}
	if err := json.Unmarshal(bodyBytes, &raw); err != nil {
		t.Fatalf("decode raw: %v", err)
	}
	if len(raw.Matches) != 1 {
		t.Fatalf("erwartet 1 match, bekam %d", len(raw.Matches))
	}
	if _, ok := raw.Matches[0]["attribute"]; !ok {
		t.Errorf("wire-key 'attribute' fehlt (Großschreibung?), keys: %v", raw.Matches[0])
	}
	if _, ok := raw.Matches[0]["contracts"]; !ok {
		t.Errorf("wire-key 'contracts' fehlt (Großschreibung?), keys: %v", raw.Matches[0])
	}

	var out struct {
		Matches []core.AttributeMatch `json:"matches"`
	}
	if err := json.Unmarshal(bodyBytes, &out); err != nil {
		t.Fatalf("decode out: %v", err)
	}
	if len(out.Matches) != 1 {
		t.Fatalf("erwartet 1 match, bekam %d: %+v", len(out.Matches), out.Matches)
	}
	if len(out.Matches[0].Contracts) != 1 || out.Matches[0].Contracts[0].ID != b.ID {
		t.Errorf("falscher treffer (erwartet nur aktive %d): %+v", b.ID, out.Matches[0].Contracts)
	}
	if a.ID == b.ID {
		t.Error("testdaten fehlerhaft")
	}

	// Contract ohne Attribute → leere Matches (nicht null).
	rec = do(t, srv, cookie, "GET", "/api/contracts/3/duplicates", "")
	out = struct {
		Matches []core.AttributeMatch `json:"matches"`
	}{}
	mustDecode(t, rec, &out)
	if out.Matches == nil {
		t.Error("matches sollte leeres array sein, nicht null")
	}

	// Unbekannte ID → 404.
	rec = do(t, srv, cookie, "GET", "/api/contracts/999/duplicates", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}

	// Ungültige ID → 400.
	rec = do(t, srv, cookie, "GET", "/api/contracts/abc/duplicates", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("erwartet 400, bekam %d", rec.Code)
	}
}

func TestContractGetIncludesAttributes(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{
		Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "k", Type: core.AttrTypeText, Value: "v"}},
	})
	rec := do(t, srv, cookie, "GET", "/api/contracts/1", "")
	var c core.Contract
	mustDecode(t, rec, &c)
	if len(c.Attributes) != 1 || c.Attributes[0].Value != "v" {
		t.Errorf("get sollte attribute enthalten: %+v", c.Attributes)
	}
}
