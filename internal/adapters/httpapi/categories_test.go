package httpapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// catTestServer baut einen Server mit Fake-CategoryRepo + gültiger Session.
func catTestServer(t *testing.T) (*Server, *fakes.FakeCategoryRepo, *http.Cookie) {
	t.Helper()
	repo := fakes.NewFakeCategoryRepo()
	store := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{}, store, fakes.NewFakeClock(now), fakeVerifier{}).
		WithDeps(Deps{Categories: repo})
	_ = store.Create("tok", now.Add(time.Hour))
	cookie := &http.Cookie{Name: SessionCookieName, Value: "tok"}
	return srv, repo, cookie
}

func TestCategoriesListDefaultsPlusCustom(t *testing.T) {
	srv, repo, cookie := catTestServer(t)
	_ = repo.Upsert(t.Context(), core.Category{Name: "Gaming", Icon: "mdi:game", Color: "#f00"})

	rec := do(t, srv, cookie, "GET", "/api/categories", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	var list []core.Category
	mustDecode(t, rec, &list)

	// 8 Defaults + 1 custom = 9.
	if len(list) != 9 {
		t.Fatalf("erwartet 9 Kategorien, bekam %d", len(list))
	}
	// Alphabetisch sortiert → Gaming zwischen Finanzen und Mobilität.
	found := false
	for _, c := range list {
		if c.Name == "Gaming" {
			found = true
		}
	}
	if !found {
		t.Error("erwartet Gaming in der Liste")
	}
	// Defaults enthalten z.B. Streaming.
	hasStreaming := false
	for _, c := range list {
		if c.Name == "Streaming" {
			hasStreaming = true
		}
	}
	if !hasStreaming {
		t.Error("erwartet Streaming (Default) in der Liste")
	}
}

func TestCategoriesListUnauthenticated(t *testing.T) {
	srv, _, _ := catTestServer(t)
	rec := do(t, srv, nil, "GET", "/api/categories", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekam %d", rec.Code)
	}
}

func TestCategoryCreate(t *testing.T) {
	srv, repo, cookie := catTestServer(t)
	body := `{"name":"Gaming","icon":"mdi:controller","color":"#ff0000"}`
	rec := do(t, srv, cookie, "POST", "/api/categories", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var c core.Category
	mustDecode(t, rec, &c)
	if c.Name != "Gaming" || c.Icon != "mdi:controller" || c.Color != "#ff0000" {
		t.Errorf("überraschend: %+v", c)
	}
	// Muss im Repo gelandet sein.
	list, _ := repo.List(t.Context())
	if len(list) != 1 || list[0].Name != "Gaming" {
		t.Errorf("erwartet Gaming im Repo, bekam %+v", list)
	}
}

func TestCategoryCreateInvalid(t *testing.T) {
	srv, _, cookie := catTestServer(t)
	tests := []struct{ name, body string }{
		{"name leer", `{"name":"","icon":"x","color":"#fff"}`},
		{"name leerzeichen", `{"name":"   ","icon":"x","color":"#fff"}`},
		{"kaputtes json", `{`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, cookie, "POST", "/api/categories", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("erwartet 400, bekam %d (%s)", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCategoryCreateUnauthenticated(t *testing.T) {
	srv, _, _ := catTestServer(t)
	rec := do(t, srv, nil, "POST", "/api/categories", `{"name":"X"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekam %d", rec.Code)
	}
}
