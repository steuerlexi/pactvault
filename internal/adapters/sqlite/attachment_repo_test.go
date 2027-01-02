package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

func att(contractID int64, name, stored string) core.Attachment {
	return core.Attachment{
		ContractID:  contractID,
		Filename:    name,
		StoredName:  stored,
		ContentType: "application/pdf",
		Size:        123,
		CreatedAt:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestAttachmentRepoCRUD(t *testing.T) {
	repo := NewAttachmentRepo(testDB(t))
	ctx := context.Background()

	// Create
	a, err := repo.Create(ctx, att(1, "vertrag.pdf", "s1"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if a.ID == 0 || a.CreatedAt.IsZero() {
		t.Errorf("create liefert unvollständigen Anhang: %+v", a)
	}
	b, err := repo.Create(ctx, att(1, "foto.png", "s2"))
	if err != nil {
		t.Fatalf("create 2: %v", err)
	}
	c, err := repo.Create(ctx, att(2, "andere.pdf", "s3"))
	if err != nil {
		t.Fatalf("create 3: %v", err)
	}

	// Get
	got, err := repo.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Filename != "vertrag.pdf" || got.StoredName != "s1" || got.ContentType != "application/pdf" || got.Size != 123 {
		t.Errorf("get falsch: %+v", got)
	}
	if _, err := repo.Get(ctx, 99999); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("erwartet ErrNotFound, bekommen %v", err)
	}

	// ListByContract — nur Contract 1, sortiert nach ID
	list, err := repo.ListByContract(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Errorf("listByContract falsch: %+v", list)
	}
	empty, err := repo.ListByContract(ctx, 999)
	if err != nil || len(empty) != 0 {
		t.Errorf("leere Liste erwartet: %v / %v", empty, err)
	}

	// Delete
	if err := repo.Delete(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, a.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("nach Delete: erwartet ErrNotFound, bekommen %v", err)
	}
	if err := repo.Delete(ctx, a.ID); err == nil {
		t.Error("zweiter Delete sollte Fehler geben")
	}

	// DeleteByContract (Kaskade) — liefert die gelöschten Metadaten
	deleted, err := repo.DeleteByContract(ctx, 1)
	if err != nil {
		t.Fatalf("deleteByContract: %v", err)
	}
	if len(deleted) != 1 || deleted[0].StoredName != "s2" {
		t.Errorf("deleteByContract-Rückgabe falsch: %+v", deleted)
	}
	rest, _ := repo.ListByContract(ctx, 1)
	if len(rest) != 0 {
		t.Errorf("nach Kaskade noch Einträge: %+v", rest)
	}
	if _, err := repo.Get(ctx, c.ID); err != nil {
		t.Errorf("fremder Vertrag darf nicht betroffen sein: %v", err)
	}
}

func TestAttachmentRepoUniqueStoredName(t *testing.T) {
	repo := NewAttachmentRepo(testDB(t))
	ctx := context.Background()
	if _, err := repo.Create(ctx, att(1, "a.pdf", "dup")); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := repo.Create(ctx, att(2, "b.pdf", "dup")); err == nil {
		t.Error("doppelter stored_name sollte scheitern (UNIQUE)")
	}
}

func TestAttachmentRepoMigrationIdempotent(t *testing.T) {
	db := testDB(t)
	// Migrate mehrfach (Bestands-DB-Muster)
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate 2: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate 3: %v", err)
	}
	repo := NewAttachmentRepo(db)
	if _, err := repo.Create(context.Background(), att(1, "x.pdf", "s")); err != nil {
		t.Fatalf("create nach Mehrfach-Migrate: %v", err)
	}
}
