package reminder

import (
	"context"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

func TestSchedulerCalendarHookCalled(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	s := NewScheduler(repo, nil, fakes.NewFakeClock(time.Now()), 3, 14)
	calls := 0
	s.WithCalendarSync(func(ctx context.Context) { calls++ })
	s.checkAndNotify(context.Background())
	if calls != 1 {
		t.Errorf("erwartet 1 Sync-Aufruf, bekommen %d", calls)
	}
}

func TestSchedulerNilCalendarHookNoPanic(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	s := NewScheduler(repo, nil, fakes.NewFakeClock(time.Now()), 3, 14)
	s.checkAndNotify(context.Background()) // darf nicht panicken
}

func TestSchedulerCalendarHookReceivesContext(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(core.Contract{ID: 1, Name: "X", Category: "C", Cost: 1, Cycle: core.CycleMonthly, Status: core.StatusActive})
	s := NewScheduler(repo, nil, fakes.NewFakeClock(time.Now()), 3, 14)
	gotCtx := false
	s.WithCalendarSync(func(ctx context.Context) {
		if ctx != nil {
			gotCtx = true
		}
	})
	s.checkAndNotify(context.Background())
	if !gotCtx {
		t.Error("Sync-Hook bekam kein Context")
	}
}
