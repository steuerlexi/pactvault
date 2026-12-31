package fakes

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

func TestFakeContractRepo_CRUD(t *testing.T) {
	repo := NewFakeContractRepo()
	ctx := context.Background()

	created, err := repo.Create(ctx, core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("erwartet gesetzte ID")
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil || got.Name != "A" {
		t.Fatalf("get: %v / %+v", err, got)
	}

	got.Name = "A2"
	updated, err := repo.Update(ctx, got)
	if err != nil || updated.Name != "A2" {
		t.Fatalf("update: %v / %+v", err, updated)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(ctx, created.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("erwartet ErrNotFound nach Delete, bekam %v", err)
	}
}

func TestFakeContractRepo_Filter(t *testing.T) {
	repo := NewFakeContractRepo()
	ctx := context.Background()
	repo.Seed(core.Contract{Name: "Netflix", Provider: "Netflix Inc", Category: "Streaming", Cost: 12, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "HUK", Provider: "HUK24", Category: "Versicherung", Cost: 45, Cycle: core.CycleYearly, Status: core.StatusCancelled})

	all, _ := repo.List(ctx, core.Filter{})
	if len(all) != 2 {
		t.Fatalf("erwartet 2, bekam %d", len(all))
	}

	byCat, _ := repo.List(ctx, core.Filter{Category: "Streaming"})
	if len(byCat) != 1 || byCat[0].Name != "Netflix" {
		t.Errorf("Kategorie-Filter falsch: %+v", byCat)
	}

	byStatus, _ := repo.List(ctx, core.Filter{Status: "cancelled"})
	if len(byStatus) != 1 || byStatus[0].Name != "HUK" {
		t.Errorf("Status-Filter falsch: %+v", byStatus)
	}

	byQuery, _ := repo.List(ctx, core.Filter{Query: "huk"})
	if len(byQuery) != 1 || byQuery[0].Name != "HUK" {
		t.Errorf("Such-Filter falsch: %+v", byQuery)
	}
}

func TestFakeContractRepo_MarkReminded(t *testing.T) {
	repo := NewFakeContractRepo()
	ctx := context.Background()
	c := repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})
	day := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if err := repo.MarkReminded(ctx, c.ID, day); err != nil {
		t.Fatalf("markreminded: %v", err)
	}
	got, _ := repo.Get(ctx, c.ID)
	if got.LastReminderDate == nil || !got.LastReminderDate.Equal(day) {
		t.Errorf("erwartet LastReminderDate=%v, bekam %v", day, got.LastReminderDate)
	}
}

func TestFakeContractRepo_MarkCancellationReminded(t *testing.T) {
	repo := NewFakeContractRepo()
	ctx := context.Background()
	c := repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive, NoticeMonths: 3})
	day := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if err := repo.MarkCancellationReminded(ctx, c.ID, day); err != nil {
		t.Fatalf("markcancellationreminded: %v", err)
	}
	got, _ := repo.Get(ctx, c.ID)
	if got.LastCancellationReminderDate == nil || !got.LastCancellationReminderDate.Equal(day) {
		t.Errorf("erwartet LastCancellationReminderDate=%v, bekam %v", day, got.LastCancellationReminderDate)
	}
	// Unabhängigkeit: Zahlungserinnerung bleibt unangetastet.
	if got.LastReminderDate != nil {
		t.Errorf("LastReminderDate unexpected: %v", got.LastReminderDate)
	}
}

func TestFakeNotifier(t *testing.T) {
	n := &FakeNotifier{}
	ctx := context.Background()
	msg := core.Message{Text: "hi"}
	if err := n.Notify(ctx, msg); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if n.Count() != 1 {
		t.Errorf("erwartet 1 Nachricht, bekam %d", n.Count())
	}
}

func TestFakeClock(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewFakeClock(base)
	if !c.Now().Equal(base) {
		t.Error("erwartet base")
	}
	c.Add(24 * time.Hour)
	if !c.Now().Equal(base.Add(24 * time.Hour)) {
		t.Error("erwartet +1 Tag")
	}
}

func TestFakeSessionStore(t *testing.T) {
	s := NewFakeSessionStore()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := s.Create("tok", now.Add(time.Hour)); err != nil {
		t.Fatalf("create: %v", err)
	}
	if !s.Valid("tok", now) {
		t.Error("erwartet gültig innerhalb expiry")
	}
	if s.Valid("tok", now.Add(2*time.Hour)) {
		t.Error("erwartet abgelaufen nach expiry")
	}
	s.Delete("tok")
	if s.Valid("tok", now) {
		t.Error("erwartet ungültig nach Delete")
	}
}
