package httpapi

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// attachmentServer baut einen Server mit Anhang-Deps + gültiger Session.
// MaxUploadMB = 1, damit Größen-Limits klein testbar sind.
func attachmentServer(t *testing.T) (*Server, *fakes.FakeContractRepo, *fakes.FakeAttachmentRepo, *fakes.FakeFileStore, *http.Cookie) {
	t.Helper()
	repo := fakes.NewFakeContractRepo()
	attRepo := fakes.NewFakeAttachmentRepo()
	store := fakes.NewFakeFileStore()
	sessions := fakes.NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv := New(config.Config{MaxUploadMB: 1}, sessions, fakes.NewFakeClock(now), fakeVerifier{}).
		WithDeps(Deps{Contracts: repo, Attachments: attRepo, Files: store, MaxUploadMB: 1})
	_ = sessions.Create("tok", now.Add(time.Hour))
	cookie := &http.Cookie{Name: SessionCookieName, Value: "tok"}
	return srv, repo, attRepo, store, cookie
}

// doMultipart schickt einen Multipart-Request mit einer Datei.
func doMultipart(t *testing.T, srv *Server, cookie *http.Cookie, method, target, filename, content string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("formfile: %v", err)
	}
	_, _ = fw.Write([]byte(content))
	_ = mw.Close()

	r := httptest.NewRequest(method, target, &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	return rec
}

func TestAttachmentsUnauthenticated(t *testing.T) {
	srv, _, _, _, _ := attachmentServer(t)
	cases := []struct{ method, target string }{
		{"GET", "/api/contracts/1/attachments"},
		{"POST", "/api/contracts/1/attachments"},
		{"GET", "/api/attachments/1"},
		{"DELETE", "/api/attachments/1"},
	}
	for _, c := range cases {
		rec := do(t, srv, nil, c.method, c.target, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s ohne Session: erwartet 401, bekam %d", c.method, c.target, rec.Code)
		}
	}
}

func TestAttachmentUpload(t *testing.T) {
	srv, repo, attRepo, store, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "Strom", Category: "E", Cost: 50, Cycle: core.CycleMonthly, Status: core.StatusActive})

	rec := doMultipart(t, srv, cookie, "POST", "/api/contracts/"+itoa2(c.ID)+"/attachments", "vertrag.pdf", "PDF-INHALT")
	if rec.Code != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d: %s", rec.Code, rec.Body.String())
	}
	var a core.Attachment
	mustDecode(t, rec, &a)
	if a.ID == 0 || a.ContractID != c.ID || a.Filename != "vertrag.pdf" || a.Size != int64(len("PDF-INHALT")) {
		t.Errorf("metadaten falsch: %+v", a)
	}
	if a.StoredName != "" {
		t.Errorf("stored_name darf nicht im JSON stehen: %+v", a)
	}
	list, _ := attRepo.ListByContract(context.Background(), c.ID)
	if len(list) != 1 {
		t.Errorf("erwartet 1 Eintrag im repo, bekommen %d", len(list))
	} else if !store.Has(list[0].StoredName) {
		t.Error("datei fehlt im store")
	}
}

func TestAttachmentUploadUnknownContract(t *testing.T) {
	srv, _, _, _, cookie := attachmentServer(t)
	rec := doMultipart(t, srv, cookie, "POST", "/api/contracts/999/attachments", "x.pdf", "hallo")
	if rec.Code != http.StatusNotFound {
		t.Errorf("erwartet 404, bekam %d", rec.Code)
	}
}

func TestAttachmentUploadTooMany(t *testing.T) {
	srv, repo, attRepo, _, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	for i := 0; i < core.MaxAttachmentsPerContract; i++ {
		_, err := attRepo.Create(context.Background(), core.Attachment{
			ContractID: c.ID, Filename: "a.pdf", StoredName: itoa2(int64(i+1)) + ".pdf",
		})
		if err != nil {
			t.Fatalf("seed %d: %v", i, err)
		}
	}
	rec := doMultipart(t, srv, cookie, "POST", "/api/contracts/"+itoa2(c.ID)+"/attachments", "zu-viel.pdf", "x")
	if rec.Code != http.StatusConflict {
		t.Errorf("erwartet 409, bekam %d", rec.Code)
	}
}

func TestAttachmentUploadTooLarge(t *testing.T) {
	srv, repo, attRepo, _, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	big := strings.Repeat("a", 1<<20+1) // 1 MB + 1 Byte bei Limit 1 MB
	rec := doMultipart(t, srv, cookie, "POST", "/api/contracts/"+itoa2(c.ID)+"/attachments", "groß.pdf", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("erwartet 413, bekam %d", rec.Code)
	}
	// Kein Eintrag trotz abgelehntem Upload.
	list, _ := attRepo.ListByContract(context.Background(), c.ID)
	if len(list) != 0 {
		t.Errorf("trotz 413 ein Eintrag im repo: %+v", list)
	}
}

func TestAttachmentUploadEmptyName(t *testing.T) {
	srv, repo, _, _, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	// Multipart mit leerem Dateinamen
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "")
	_, _ = fw.Write([]byte("daten"))
	_ = mw.Close()
	r := httptest.NewRequest("POST", "/api/contracts/"+itoa2(c.ID)+"/attachments", &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("erwartet 400 bei leerem Namen, bekam %d", rec.Code)
	}
}

func TestAttachmentListAndDownloadAndDelete(t *testing.T) {
	srv, repo, attRepo, store, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	target := "/api/contracts/" + itoa2(c.ID) + "/attachments"

	// Leer
	rec := do(t, srv, cookie, "GET", target, "")
	var listOut struct {
		Attachments []core.Attachment `json:"attachments"`
	}
	mustDecode(t, rec, &listOut)
	if rec.Code != 200 || len(listOut.Attachments) != 0 {
		t.Fatalf("leere Liste erwartet: %d %+v", rec.Code, listOut)
	}

	// Upload
	up := doMultipart(t, srv, cookie, "POST", target, "bericht.pdf", "BERICHT")
	var a core.Attachment
	mustDecode(t, up, &a)

	// Liste mit einem Eintrag
	rec = do(t, srv, cookie, "GET", target, "")
	mustDecode(t, rec, &listOut)
	if len(listOut.Attachments) != 1 || listOut.Attachments[0].Filename != "bericht.pdf" {
		t.Errorf("liste falsch: %+v", listOut)
	}

	// Download
	dl := do(t, srv, cookie, "GET", "/api/attachments/"+itoa2(a.ID), "")
	if dl.Code != http.StatusOK {
		t.Fatalf("download: %d", dl.Code)
	}
	body, _ := io.ReadAll(dl.Body)
	if string(body) != "BERICHT" {
		t.Errorf("download-inhalt falsch: %q", body)
	}
	if cd := dl.Header().Get("Content-Disposition"); !strings.Contains(cd, "bericht.pdf") {
		t.Errorf("content-disposition fehlt name: %q", cd)
	}

	// Delete — StoredName kommt aus dem Repo (im JSON ist er json:"-").
	stored := ""
	if al, _ := attRepo.ListByContract(context.Background(), c.ID); len(al) == 1 {
		stored = al[0].StoredName
	}
	del := do(t, srv, cookie, "DELETE", "/api/attachments/"+itoa2(a.ID), "")
	if del.Code != http.StatusNoContent {
		t.Errorf("erwartet 204, bekam %d", del.Code)
	}
	if stored != "" && store.Has(stored) {
		t.Error("datei nach delete noch im store")
	}
	again := do(t, srv, cookie, "DELETE", "/api/attachments/"+itoa2(a.ID), "")
	if again.Code != http.StatusNotFound {
		t.Errorf("zweiter delete: erwartet 404, bekam %d", again.Code)
	}
}

func TestContractDeleteCascadesAttachments(t *testing.T) {
	srv, repo, attRepo, store, cookie := attachmentServer(t)
	c := repo.Seed(core.Contract{Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	for _, name := range []string{"a.pdf", "b.png"} {
		_, err := attRepo.Create(context.Background(), core.Attachment{
			ContractID: c.ID, Filename: name, StoredName: "stored-" + name, Size: 1,
		})
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
		_, _ = store.Save(context.Background(), "stored-"+name, strings.NewReader("x"))
	}

	rec := do(t, srv, cookie, "DELETE", "/api/contracts/"+itoa2(c.ID), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("contract-delete: %d", rec.Code)
	}
	left, _ := attRepo.ListByContract(context.Background(), c.ID)
	if len(left) != 0 {
		t.Errorf("anhänge nach kaskade noch da: %+v", left)
	}
	if store.Has("stored-a.pdf") || store.Has("stored-b.png") {
		t.Error("dateien nach kaskade noch im store")
	}
}

func TestContractListAttachmentCount(t *testing.T) {
	srv, repo, attRepo, _, cookie := attachmentServer(t)
	c1 := repo.Seed(core.Contract{Name: "Eins", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "Zwei", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	for i := 0; i < 3; i++ {
		_, err := attRepo.Create(context.Background(), core.Attachment{
			ContractID: c1.ID, Filename: "x.pdf", StoredName: itoa2(int64(i)) + ".pdf",
		})
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	rec := do(t, srv, cookie, "GET", "/api/contracts", "")
	var out []map[string]any
	mustDecode(t, rec, &out)
	counts := map[string]int{}
	for _, item := range out {
		name, _ := item["name"].(string)
		cnt, _ := item["attachment_count"].(float64)
		counts[name] = int(cnt)
	}
	if counts["Eins"] != 3 {
		t.Errorf("attachment_count Eins = %d, erwartet 3 (liste: %v)", counts["Eins"], out)
	}
	if _, ok := counts["Zwei"]; !ok {
		t.Error("Zwei fehlt in der liste")
	} else if counts["Zwei"] != 0 {
		t.Errorf("attachment_count Zwei = %d, erwartet 0", counts["Zwei"])
	}
}

func itoa2(i int64) string { return strconv.FormatInt(i, 10) }
