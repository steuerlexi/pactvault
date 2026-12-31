package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/steuerlexi/pactpilot/internal/core"
)

// testDB öffnet eine frische temporäre DB (sauber pro Test).
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func ptrT(t time.Time) *time.Time { return &t }

func TestContractRepoCRUD(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()

	created, err := repo.Create(ctx, core.Contract{
		Name: "Netflix", Category: "Streaming", Provider: "Netflix Inc",
		Cost: 12.99, Cycle: core.CycleMonthly, Status: core.StatusActive,
		NextPayment: ptrT(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("erwartet gesetzte ID")
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Netflix" || got.Cost != 12.99 || got.Cycle != core.CycleMonthly {
		t.Errorf("überraschend: %+v", got)
	}
	if got.NextPayment == nil || !got.NextPayment.Equal(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("next_payment falsch: %v", got.NextPayment)
	}

	got.Cost = 14.99
	updated, err := repo.Update(ctx, got)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Cost != 14.99 {
		t.Errorf("update cost: %v", updated.Cost)
	}
	if updated.CreatedAt.IsZero() {
		t.Error("update sollte created_at erhalten (vollständiger Reload)")
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("erwartet ErrNotFound nach Delete, bekam %v", err)
	}
}

func TestContractRepoFilter(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()
	repo.Create(ctx, core.Contract{Name: "Netflix", Provider: "Netflix Inc", Category: "Streaming", Cost: 12, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Create(ctx, core.Contract{Name: "HUK", Provider: "HUK24", Category: "Versicherung", Cost: 45, Cycle: core.CycleYearly, Status: core.StatusCancelled})

	all, _ := repo.List(ctx, core.Filter{})
	if len(all) != 2 {
		t.Fatalf("erwartet 2, bekam %d", len(all))
	}
	byCat, _ := repo.List(ctx, core.Filter{Category: "Streaming"})
	if len(byCat) != 1 || byCat[0].Name != "Netflix" {
		t.Errorf("kategorie-filter falsch: %+v", byCat)
	}
	byStatus, _ := repo.List(ctx, core.Filter{Status: "cancelled"})
	if len(byStatus) != 1 || byStatus[0].Name != "HUK" {
		t.Errorf("status-filter falsch: %+v", byStatus)
	}
	byQuery, _ := repo.List(ctx, core.Filter{Query: "huk"})
	if len(byQuery) != 1 || byQuery[0].Name != "HUK" {
		t.Errorf("such-filter falsch: %+v", byQuery)
	}
}

func TestMarkReminded(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	ctx := context.Background()
	c, _ := repo.Create(ctx, core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})
	day := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if err := repo.MarkReminded(ctx, c.ID, day); err != nil {
		t.Fatalf("markreminded: %v", err)
	}
	got, _ := repo.Get(ctx, c.ID)
	if got.LastReminderDate == nil || !got.LastReminderDate.Equal(day) {
		t.Errorf("erwartet last_reminder %v, bekam %v", day, got.LastReminderDate)
	}
}

func TestGetNotFound(t *testing.T) {
	repo := NewContractRepo(testDB(t))
	if _, err := repo.Get(context.Background(), 999); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("erwartet ErrNotFound, bekam %v", err)
	}
}

func TestCategoryRepoUpsertList(t *testing.T) {
	repo := NewCategoryRepo(testDB(t))
	ctx := context.Background()
	if err := repo.Upsert(ctx, core.Category{Name: "Gaming", Icon: "mdi:controller", Color: "#f00"}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := repo.Upsert(ctx, core.Category{Name: "Gaming", Icon: "mdi:controller", Color: "#00f"}); err != nil {
		t.Fatalf("upsert 2: %v", err)
	}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].Color != "#00f" {
		t.Errorf("überraschende list: %+v", list)
	}
}
