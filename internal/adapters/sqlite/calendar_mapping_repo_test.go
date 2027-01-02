package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
)

func TestCalendarMappingRepoSetListDelete(t *testing.T) {
	repo := NewCalendarMappingRepo(testDB(t))
	ctx := context.Background()

	// Leer
	m, err := repo.List(ctx)
	if err != nil || len(m) != 0 {
		t.Fatalf("erwartet leeres Mapping, bekommen %v / %v", m, err)
	}

	// Set + List
	if err := repo.Set(ctx, "1:payment", core.MappedEvent{EventID: "evt-1", Signature: "sig-a"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := repo.Set(ctx, "2:cancellation", core.MappedEvent{EventID: "evt-2", Signature: "sig-b"}); err != nil {
		t.Fatalf("set 2: %v", err)
	}
	m, err = repo.List(ctx)
	if err != nil || len(m) != 2 {
		t.Fatalf("erwartet 2 Einträge, bekommen %v / %v", m, err)
	}
	if m["1:payment"].EventID != "evt-1" || m["1:payment"].Signature != "sig-a" {
		t.Errorf("Eintrag falsch: %+v", m["1:payment"])
	}

	// Override
	if err := repo.Set(ctx, "1:payment", core.MappedEvent{EventID: "evt-1", Signature: "sig-neu"}); err != nil {
		t.Fatalf("override: %v", err)
	}
	m, _ = repo.List(ctx)
	if m["1:payment"].Signature != "sig-neu" || len(m) != 2 {
		t.Errorf("override falsch: %+v", m["1:payment"])
	}

	// Delete
	if err := repo.Delete(ctx, "1:payment"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	m, _ = repo.List(ctx)
	if len(m) != 1 || m["2:cancellation"].EventID != "evt-2" {
		t.Errorf("delete falsch: %+v", m)
	}

	// Delete unbekannten Key ist kein Fehler
	if err := repo.Delete(ctx, "99:payment"); err != nil {
		t.Errorf("delete unbekannt: %v", err)
	}
}

func TestCalendarMappingRepoPersistenz(t *testing.T) {
	path := filepath.Join(t.TempDir(), "persist.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	repo := NewCalendarMappingRepo(db)
	ctx := context.Background()
	if err := repo.Set(ctx, "5:payment", core.MappedEvent{EventID: "evt-5", Signature: "s"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	db2, err := Open(path) // Reopen → Migration idempotent, Daten da
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	m, err := NewCalendarMappingRepo(db2).List(ctx)
	if err != nil || len(m) != 1 || m["5:payment"].EventID != "evt-5" {
		t.Fatalf("erwartet persistierten Eintrag, bekommen %v / %v", m, err)
	}
}
