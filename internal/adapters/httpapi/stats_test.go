package httpapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// statsTestServer baut einen Server mit Fake-Repo + fixes Datum (2026-01-15).
func statsTestServer(t *testing.T) (*Server, *fakes.FakeContractRepo, *http.Cookie) {
	t.Helper()
	repo := fakes.NewFakeContractRepo()
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{}).
		WithDeps(Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo()})
	_ = store.Create("tok", now.Add(time.Hour))
	cookie := &http.Cookie{Name: SessionCookieName, Value: "tok"}
	return srv, repo, cookie
}

// tdate parst ein ISO-Datum (Test-Helfer).
func tdate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// tptr zeigt auf ein time.Time (Test-Helfer).
func tptr(t time.Time) *time.Time { return &t }

func TestStatsMonthlyTotal(t *testing.T) {
	srv, repo, cookie := statsTestServer(t)
	repo.Seed(core.Contract{Name: "A", Category: "Streaming", Cost: 30, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "B", Category: "Abo", Cost: 120, Cycle: core.CycleYearly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "C", Category: "Abo", Cost: 99, Cycle: core.CycleMonthly, Status: core.StatusCancelled})

	rec := do(t, srv, cookie, "GET", "/api/stats", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var resp statsResponse
	mustDecode(t, rec, &resp)
	// 30 + 120/12 = 40 (gekündigt ignoriert).
	if resp.MonthlyTotal != 40 {
		t.Errorf("erwartet 40, bekam %v", resp.MonthlyTotal)
	}
}

func TestStatsByCategoryEnriched(t *testing.T) {
	srv, repo, cookie := statsTestServer(t)
	repo.Seed(core.Contract{Name: "A", Category: "Streaming", Cost: 42, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "B", Category: "Abo", Cost: 120, Cycle: core.CycleYearly, Status: core.StatusActive})

	rec := do(t, srv, cookie, "GET", "/api/stats", "")
	var resp statsResponse
	mustDecode(t, rec, &resp)

	if len(resp.ByCategory) != 2 {
		t.Fatalf("erwartet 2 Kategorien, bekam %d", len(resp.ByCategory))
	}
	// Absteigend: Streaming (42) vor Abo (10).
	if resp.ByCategory[0].Category != "Streaming" || resp.ByCategory[0].Monthly != 42 {
		t.Errorf("erste: erwartet Streaming/42, bekam %+v", resp.ByCategory[0])
	}
	if resp.ByCategory[0].Icon != "mdi:television" || resp.ByCategory[0].Color != "#e91e63" {
		t.Errorf("erwartet Default-Icon/Farbe für Streaming, bekam %+v", resp.ByCategory[0])
	}
	if resp.ByCategory[1].Category != "Abo" || resp.ByCategory[1].Monthly != 10 {
		t.Errorf("zweite: erwartet Abo/10, bekam %+v", resp.ByCategory[1])
	}
}

func TestStatsForecast(t *testing.T) {
	srv, repo, cookie := statsTestServer(t)
	// now = 2026-01-15 (Fixuhr im Test-Server).
	repo.Seed(core.Contract{Name: "M", Category: "Abo", Cost: 10, Cycle: core.CycleMonthly, Status: core.StatusActive,
		NextPayment: tptr(tdate("2026-01-20"))})
	repo.Seed(core.Contract{Name: "Q", Category: "Abo", Cost: 30, Cycle: core.CycleQuarterly, Status: core.StatusActive,
		NextPayment: tptr(tdate("2026-03-01"))})

	rec := do(t, srv, cookie, "GET", "/api/stats", "")
	var resp statsResponse
	mustDecode(t, rec, &resp)

	if len(resp.Forecast) != 6 {
		t.Fatalf("erwartet 6 Buckets, bekam %d", len(resp.Forecast))
	}
	want := []float64{10, 10, 40, 10, 10, 40}
	for i, w := range want {
		if resp.Forecast[i].Total != w {
			t.Errorf("Monat %d: erwartet %v, bekam %v", i, w, resp.Forecast[i].Total)
		}
	}
}

func TestStatsForecastMonthsParam(t *testing.T) {
	srv, _, cookie := statsTestServer(t)
	rec := do(t, srv, cookie, "GET", "/api/stats?months=3", "")
	var resp statsResponse
	mustDecode(t, rec, &resp)
	if len(resp.Forecast) != 3 {
		t.Errorf("erwartet 3 Buckets, bekam %d", len(resp.Forecast))
	}

	// Clamp: months=999 → max 36.
	rec = do(t, srv, cookie, "GET", "/api/stats?months=999", "")
	mustDecode(t, rec, &resp)
	if len(resp.Forecast) != 36 {
		t.Errorf("erwartet 36 Buckets (clamp), bekam %d", len(resp.Forecast))
	}

	// Müll → Default 6.
	rec = do(t, srv, cookie, "GET", "/api/stats?months=abc", "")
	mustDecode(t, rec, &resp)
	if len(resp.Forecast) != 6 {
		t.Errorf("erwartet 6 Buckets (default), bekam %d", len(resp.Forecast))
	}
}

func TestStatsUnauthenticated(t *testing.T) {
	srv, _, _ := statsTestServer(t)
	rec := do(t, srv, nil, "GET", "/api/stats", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekam %d", rec.Code)
	}
}
