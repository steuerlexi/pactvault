package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// TestNoticeMonthsRoundtrip prüft REQ-105: notice_months übersteht
// Create/Get/Update/List.
func TestNoticeMonthsRoundtrip(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()

	created, err := repo.Create(ctx, core.Contract{
		Name: "Gym", Category: "Sport", Cost: 29.99,
		Cycle: core.CycleMonthly, Status: core.StatusActive, NoticeMonths: 3,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.NoticeMonths != 3 {
		t.Errorf("notice_months: erwartet 3, bekam %d", got.NoticeMonths)
	}

	// Update auf 0 (Frist entfernt).
	got.NoticeMonths = 0
	updated, err := repo.Update(ctx, got)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.NoticeMonths != 0 {
		t.Errorf("update notice_months: erwartet 0, bekam %d", updated.NoticeMonths)
	}

	// Default: ohne Frist → 0.
	created2, err := repo.Create(ctx, core.Contract{
		Name: "Abo", Category: "Streaming", Cost: 9,
		Cycle: core.CycleMonthly, Status: core.StatusActive,
	})
	if err != nil {
		t.Fatalf("create 2: %v", err)
	}
	got2, _ := repo.Get(ctx, created2.ID)
	if got2.NoticeMonths != 0 {
		t.Errorf("default notice_months: erwartet 0, bekam %d", got2.NoticeMonths)
	}

	// List trägt die Frist ebenfalls.
	list, err := repo.List(ctx, core.Filter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	for _, c := range list {
		if c.ID == created.ID && c.NoticeMonths != 0 {
			t.Errorf("list notice_months: erwartet 0, bekam %d", c.NoticeMonths)
		}
	}
}

// TestMarkCancellationReminded prüft REQ-107: eigene Idempotenz, unabhängig
// von last_reminder_date.
func TestMarkCancellationReminded(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()
	c, _ := repo.Create(ctx, core.Contract{
		Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly,
		Status: core.StatusActive, NoticeMonths: 1,
	})
	day := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if err := repo.MarkCancellationReminded(ctx, c.ID, day); err != nil {
		t.Fatalf("markcancellationreminded: %v", err)
	}
	got, _ := repo.Get(ctx, c.ID)
	if got.LastCancellationReminderDate == nil || !got.LastCancellationReminderDate.Equal(day) {
		t.Errorf("erwartet last_cancellation_reminder %v, bekam %v", day, got.LastCancellationReminderDate)
	}
	// Zahlungserinnerung darf nicht anfassen.
	if got.LastReminderDate != nil {
		t.Errorf("last_reminder_date unexpected: %v", got.LastReminderDate)
	}

	// Unbekannte ID → ErrNotFound.
	if err := repo.MarkCancellationReminded(ctx, 999, day); err == nil {
		t.Error("erwartet Fehler bei unbekannter ID")
	}
}

// TestMigrateAddsCancellationColumns prüft REQ-105/107: eine Legacy-DB (vor
// Phase L; Spalten fehlen) wird idempotent migriert, Bestandsdaten bleiben
// lesbar, neue Writes mit notice_months funktionieren.
func TestMigrateAddsCancellationColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	//-altes Schema (vor Phase L) ohne notice_months /
	//last_cancellation_reminder_date.
	_, err = db.Exec(`CREATE TABLE contracts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		provider TEXT NOT NULL DEFAULT '',
		cost REAL NOT NULL,
		cycle TEXT NOT NULL,
		next_payment TEXT,
		logo TEXT NOT NULL DEFAULT '',
		url TEXT NOT NULL DEFAULT '',
		details TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		last_reminder_date TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		attributes TEXT NOT NULL DEFAULT '[]'
	)`)
	if err != nil {
		t.Fatalf("legacy schema: %v", err)
	}
	_, err = db.Exec(`INSERT INTO contracts
		(name, category, cost, cycle, status, created_at, updated_at)
		VALUES ('Alt', 'Abo', 5, 'monatlich', 'active', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatalf("legacy insert: %v", err)
	}

	// Migration zweimal → idempotent.
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate (zweiter lauf): %v", err)
	}

	repo := NewContractRepo(db)
	got, err := repo.Get(context.Background(), 1)
	if err != nil {
		t.Fatalf("get legacy: %v", err)
	}
	if got.Name != "Alt" || got.NoticeMonths != 0 || got.LastCancellationReminderDate != nil {
		t.Errorf("legacy-contract falsch: %+v", got)
	}

	// Neuer Write mit Frist muss funktionieren.
	created, err := repo.Create(context.Background(), core.Contract{
		Name: "Neu", Category: "Abo", Cost: 3,
		Cycle: core.CycleYearly, Status: core.StatusActive, NoticeMonths: 2,
	})
	if err != nil {
		t.Fatalf("create nach migration: %v", err)
	}
	got2, err := repo.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get neu: %v", err)
	}
	if got2.NoticeMonths != 2 {
		t.Errorf("notice_months nach migration verloren: %+v", got2)
	}
}
