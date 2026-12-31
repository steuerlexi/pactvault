package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// testServer baut einen Server mit Fake-ContractRepo und gültiger Session.
func testServer(t *testing.T) (*Server, *fakes.FakeContractRepo, *http.Cookie) {
	t.Helper()
	repo := fakes.NewFakeContractRepo()
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{}).WithDeps(Deps{Contracts: repo})
	_ = store.Create("tok", now.Add(time.Hour))
	cookie := &http.Cookie{Name: SessionCookieName, Value: "tok"}
	return srv, repo, cookie
}

func do(t *testing.T, srv *Server, cookie *http.Cookie, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	return rec
}

func TestContractsUnauthenticated(t *testing.T) {
	srv, _, _ := testServer(t)
	rec := do(t, srv, nil, "GET", "/api/contracts", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ohne Session: erwartet 401, bekam %d", rec.Code)
	}
}

func TestContractsListEmpty(t *testing.T) {
	srv, _, cookie := testServer(t)
	rec := do(t, srv, cookie, "GET", "/api/contracts", "")
	if rec.Code != http.StatusOK {
		t.Errorf("erwartet 200, bekam %d", rec.Code)
	}
}

func TestContractCreate(t *testing.T) {
	srv, _, cookie := testServer(t)
	body := `{"name":"Netflix","category":"Streaming","cost":12.99,"cycle":"monatlich","status":"active"}`
	rec := do(t, srv, cookie, "POST", "/api/contracts", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if c.ID == 0 || c.Name != "Netflix" || c.Cost != 12.99 {
		t.Errorf("überraschend: %+v", c)
	}
}

func TestContractCreateInvalid(t *testing.T) {
	srv, _, cookie := testServer(t)
	tests := []struct{ name, body string }{
		{"cost 0", `{"name":"X","category":"A","cost":0,"cycle":"monatlich","status":"active"}`},
		{"name leer", `{"name":"","category":"A","cost":5,"cycle":"monatlich","status":"active"}`},
		{"cycle ungültig", `{"name":"X","category":"A","cost":5,"cycle":"wöchentlich","status":"active"}`},
		{"datum ungültig", `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","next_payment":"15.01.2026"}`},
		{"kaputtes json", `{`},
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

// TestContractNoticeMonths prüft REQ-105 über die API: gültig ist 0 (aus)
// und 1–24; ungültige Werte → 400 (Validierung liegt in core).
func TestContractNoticeMonths(t *testing.T) {
	srv, _, cookie := testServer(t)

	// Gültig: 3 → 201, Response enthält notice_months.
	body := `{"name":"Gym","category":"Sport","cost":29.99,"cycle":"monatlich","status":"active","notice_months":3}`
	rec := do(t, srv, cookie, "POST", "/api/contracts", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if c.NoticeMonths != 3 {
		t.Errorf("notice_months: erwartet 3, bekam %d", c.NoticeMonths)
	}

	// Default (Feld weggelassen) → 0.
	body = `{"name":"Abo","category":"Streaming","cost":9,"cycle":"monatlich","status":"active"}`
	rec = do(t, srv, cookie, "POST", "/api/contracts", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d", rec.Code)
	}
	mustDecode(t, rec, &c)
	if c.NoticeMonths != 0 {
		t.Errorf("default notice_months: erwartet 0, bekam %d", c.NoticeMonths)
	}

	// Ungültig: 25 und -1 → 400.
	for _, v := range []string{"25", "-1"} {
		body = `{"name":"X","category":"A","cost":5,"cycle":"monatlich","status":"active","notice_months":` + v + `}`
		rec = do(t, srv, cookie, "POST", "/api/contracts", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("notice_months=%s: erwartet 400, bekam %d (%s)", v, rec.Code, rec.Body.String())
		}
	}
}

// TestContractUpdateNoticeMonths prüft, dass ein Update die Frist setzt und
// wieder entfernt (0 = aus).
func TestContractUpdateNoticeMonths(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive, NoticeMonths: 3})

	body := `{"name":"A","category":"Abo","cost":5,"cycle":"monatlich","status":"active","notice_months":0}`
	rec := do(t, srv, cookie, "PUT", "/api/contracts/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if c.NoticeMonths != 0 {
		t.Errorf("Frist entfernen: erwartet 0, bekam %d", c.NoticeMonths)
	}
}

func TestContractGet(t *testing.T) {
	srv, repo, cookie := testServer(t)
	created := repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})

	rec := do(t, srv, cookie, "GET", "/api/contracts/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if c.Name != "A" || c.ID != created.ID {
		t.Errorf("erwartet A/%d, bekam %s/%d", created.ID, c.Name, c.ID)
	}
	rec = do(t, srv, cookie, "GET", "/api/contracts/999", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}

	rec = do(t, srv, cookie, "GET", "/api/contracts/abc", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("erwartet 400, bekam %d", rec.Code)
	}
}

func TestContractUpdate(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})

	body := `{"name":"A2","category":"Abo","cost":7,"cycle":"monatlich","status":"active"}`
	rec := do(t, srv, cookie, "PUT", "/api/contracts/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Contract
	mustDecode(t, rec, &c)
	if c.Name != "A2" || c.Cost != 7 {
		t.Errorf("überraschend: %+v", c)
	}

	rec = do(t, srv, cookie, "PUT", "/api/contracts/999", body)
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}
}

func TestContractDelete(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})

	rec := do(t, srv, cookie, "DELETE", "/api/contracts/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekam %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("erwartet leeren Body bei 204, bekam %q", rec.Body.String())
	}
	if _, err := repo.Get(t.Context(), 1); err != core.ErrNotFound {
		t.Errorf("erwartet ErrNotFound nach Delete, bekam %v", err)
	}

	rec = do(t, srv, cookie, "DELETE", "/api/contracts/999", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}
}

func TestContractListFilter(t *testing.T) {
	srv, repo, cookie := testServer(t)
	repo.Seed(core.Contract{Name: "Netflix", Provider: "Netflix Inc", Category: "Streaming", Cost: 12, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "HUK", Provider: "HUK24", Category: "Versicherung", Cost: 45, Cycle: core.CycleYearly, Status: core.StatusCancelled})

	rec := do(t, srv, cookie, "GET", "/api/contracts?category=Streaming", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	var list []core.Contract
	mustDecode(t, rec, &list)
	if len(list) != 1 || list[0].Name != "Netflix" {
		t.Errorf("kategorie-filter falsch: %+v", list)
	}

	rec = do(t, srv, cookie, "GET", "/api/contracts?q=huk", "")
	list = nil
	mustDecode(t, rec, &list)
	if len(list) != 1 || list[0].Name != "HUK" {
		t.Errorf("such-filter falsch: %+v", list)
	}
}

func mustDecode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode: %v", err)
	}
}
