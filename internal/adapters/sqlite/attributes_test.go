package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/steuerlexi/pactvault/internal/core"
)

func TestContractAttributesRoundtrip(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()

	created, err := repo.Create(ctx, core.Contract{
		Name: "Hausrat", Category: "Versicherung", Cost: 30,
		Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{
			{Key: "Versicherungsschutz", Type: core.AttrTypeText, Value: "Hausrat"},
			{Key: "Summe", Type: core.AttrTypeNumber, Value: "500000"},
			{Key: "Garantie bis", Type: core.AttrTypeDate, Value: "2028-06-30"},
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Attributes) != 3 {
		t.Fatalf("erwartet 3 attribute, bekam %d: %+v", len(got.Attributes), got.Attributes)
	}
	// Geordnete Liste muss erhalten bleiben.
	if got.Attributes[0].Key != "Versicherungsschutz" || got.Attributes[2].Key != "Garantie bis" {
		t.Errorf("reihenfolge verloren: %+v", got.Attributes)
	}
	if got.Attributes[1].Type != core.AttrTypeNumber || got.Attributes[1].Value != "500000" {
		t.Errorf("wert/typ falsch: %+v", got.Attributes[1])
	}

	// Update mit geänderten Attributen.
	got.Attributes[0].Value = "Hausrat + Haftpflicht"
	got.Attributes = got.Attributes[:2]
	updated, err := repo.Update(ctx, got)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(updated.Attributes) != 2 || updated.Attributes[0].Value != "Hausrat + Haftpflicht" {
		t.Errorf("update attribute falsch: %+v", updated.Attributes)
	}

	// List enthält die Attribute ebenfalls.
	list, err := repo.List(ctx, core.Filter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || len(list[0].Attributes) != 2 {
		t.Errorf("list attribute falsch: %+v", list)
	}
}

func TestContractAttributesEmpty(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()
	created, err := repo.Create(ctx, core.Contract{
		Name: "A", Category: "Abo", Cost: 5,
		Cycle: core.CycleMonthly, Status: core.StatusActive,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Attributes) != 0 {
		t.Errorf("erwartet leere attribute, bekam %+v", got.Attributes)
	}
}

// TestMigrateAddsAttributesColumn prüft REQ-098: eine Legacy-DB (Spalte fehlt)
// wird idempotent migriert; Bestandsdaten bleiben lesbar, neue Writes ok.
func TestMigrateAddsAttributesColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	//-altes Schema (vor Phase I) ohne attributes-Spalte.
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
		updated_at TEXT NOT NULL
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
	if got.Name != "Alt" || len(got.Attributes) != 0 {
		t.Errorf("legacy-contract falsch: %+v", got)
	}

	// Neuer Write mit Attributen muss funktionieren.
	created, err := repo.Create(context.Background(), core.Contract{
		Name: "Neu", Category: "Abo", Cost: 3,
		Cycle: core.CycleMonthly, Status: core.StatusActive,
		Attributes: []core.Attribute{{Key: "k", Type: core.AttrTypeText, Value: "v"}},
	})
	if err != nil {
		t.Fatalf("create nach migration: %v", err)
	}
	got2, err := repo.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("get neu: %v", err)
	}
	if len(got2.Attributes) != 1 || got2.Attributes[0].Value != "v" {
		t.Errorf("attribute nach migration verloren: %+v", got2.Attributes)
	}
}
