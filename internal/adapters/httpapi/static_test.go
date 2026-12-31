package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/steuerlexi/pactpilot/internal/adapters/config"
	"github.com/steuerlexi/pactpilot/internal/core/fakes"
)

// spaServer baut einen Server mit einem einfachen In-Memory-Frontend.
func spaServer(t *testing.T) *Server {
	t.Helper()
	fsys := fstest.MapFS{
		"index.html":     &fstest.MapFile{Data: []byte("<html>SPA-APP</html>")},
		"assets/app.js":  &fstest.MapFile{Data: []byte("console.log(1)")},
		"assets/app.css": &fstest.MapFile{Data: []byte("body{}")},
	}
	return New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{}).
		WithStatic(fsys)
}

func TestSPA_RootServesIndex(t *testing.T) {
	srv := spaServer(t)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "SPA-APP") {
		t.Errorf("erwartet index.html-Inhalt, bekam %q", rec.Body.String())
	}
}

func TestSPA_UnknownRouteFallsBackToIndex(t *testing.T) {
	srv := spaServer(t)
	// Client-Route (z.B. /#/contract/42 wird als /contract/42 angefragt nach Reload).
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/contract/42", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200 (Fallback), bekam %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "SPA-APP") {
		t.Errorf("erwartet index.html-Fallback, bekam %q", rec.Body.String())
	}
}

func TestSPA_ServesAsset(t *testing.T) {
	srv := spaServer(t)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/assets/app.js", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "console.log") {
		t.Errorf("erwartet asset-Inhalt, bekam %q", rec.Body.String())
	}
}

func TestSPA_APIPathIs404NotSPA(t *testing.T) {
	srv := spaServer(t)
	// /api/unknown trifft keine spezifische Route → Catch-all → muss 404-JSON sein.
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/unknown", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("erwartet JSON-Content-Type, bekam %q", ct)
	}
}

func TestSPA_NoStaticMeansNoCatchAll(t *testing.T) {
	// Ohne WithStatic gibt es keinen Catch-all → / ist 404.
	srv := New(config.Config{}, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{})
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404 ohne Static, bekam %d", rec.Code)
	}
}
