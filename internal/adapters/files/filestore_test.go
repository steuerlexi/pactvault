package files

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
)

func TestFileStoreSaveLoadDelete(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "attachments")
	store := NewFileStore(dir)
	ctx := context.Background()

	// Save
	n, err := store.Save(ctx, "abc.pdf", strings.NewReader("INHOLD"))
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if n != 6 {
		t.Errorf("erwartet 6 Bytes, bekommen %d", n)
	}

	// Load
	rc, err := store.Load(ctx, "abc.pdf")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	body, _ := io.ReadAll(rc)
	rc.Close()
	if string(body) != "INHOLD" {
		t.Errorf("inhalt falsch: %q", body)
	}

	// Delete
	if err := store.Delete(ctx, "abc.pdf"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Load(ctx, "abc.pdf"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("erwartet ErrNotFound nach Delete, bekommen %v", err)
	}

	// Delete Unbekanntes ist idempotent (kein Fehler)
	if err := store.Delete(ctx, "gibts-nicht.pdf"); err != nil {
		t.Errorf("delete unbekannt sollte nil sein: %v", err)
	}
}

func TestFileStoreLoadUnknown(t *testing.T) {
	store := NewFileStore(filepath.Join(t.TempDir(), "attachments"))
	if _, err := store.Load(context.Background(), "fehlend.pdf"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("erwartet ErrNotFound, bekommen %v", err)
	}
}

func TestFileStoreTraversalDefense(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "attachments")
	store := NewFileStore(dir)
	ctx := context.Background()

	// Speichern mit Traversal-Versuch wird strikt abgelehnt (core liefert
	// saubere Namen; alles andere ist ein Bug/Angriff).
	if _, err := store.Save(ctx, "ok.bin", strings.NewReader("x")); err != nil {
		t.Fatalf("gültiger save sollte klappen: %v", err)
	}
	for _, evil := range []string{"../evil.pdf", "..\\evil.pdf", "/abs/evil.pdf", "..", "sub/x.bin"} {
		if _, err := store.Save(ctx, evil, strings.NewReader("x")); err == nil {
			t.Errorf("save(%q) sollte abgelehnt werden", evil)
		}
	}
	// Keine evil-Datei im Anhang-Dir
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), "evil") {
			t.Errorf("unerwartete datei im dir: %s", e.Name())
		}
	}
}

func TestFileStoreCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tief", "attachments")
	store := NewFileStore(dir)
	if _, err := store.Save(context.Background(), "x.bin", strings.NewReader("y")); err != nil {
		t.Fatalf("save mit nicht-existentem dir: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("dir wurde nicht angelegt: %v", err)
	}
}
