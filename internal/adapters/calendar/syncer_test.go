package calendar

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

func date2(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func ptr2(t time.Time) *time.Time { return &t }

func activeContract(id int64, name string, next time.Time) core.Contract {
	return core.Contract{
		ID: id, Name: name, Category: "Streaming", Provider: "P",
		Cost: 5, Cycle: core.CycleMonthly, NextPayment: &next,
		Status: core.StatusActive,
	}
}

func TestSyncCreatesAll(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(activeContract(1, "A", date2("2026-02-01")))
	repo.Seed(activeContract(2, "B", date2("2026-03-01")))
	mapping := fakes.NewFakeCalendarMappingRepo()
	sink := fakes.NewFakeCalendarSink()
	s := NewSyncer(repo, mapping, sink, fakes.NewFakeClock(date2("2026-01-10")))

	res, err := s.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Created != 2 || res.Updated != 0 || res.Deleted != 0 {
		t.Errorf("erwartet 2 Creates, bekommen %+v", res)
	}
	m, _ := mapping.List(context.Background())
	if len(m) != 2 {
		t.Errorf("erwartet 2 Mapping-Einträge, bekommen %d", len(m))
	}
	for key, mapped := range m {
		if mapped.EventID == "" || mapped.Signature == "" {
			t.Errorf("Mapping-Eintrag %q unvollständig: %+v", key, mapped)
		}
	}
	if len(sink.Upserts) != 2 {
		t.Errorf("erwartet 2 Upserts, bekommen %d", len(sink.Upserts))
	}
}

func TestSyncUpdatesStaleSignature(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(activeContract(1, "A", date2("2026-02-01")))
	mapping := fakes.NewFakeCalendarMappingRepo()
	ctx := context.Background()
	// Alter Stand: gleiche Event-ID, veraltete Signatur
	_ = mapping.Set(ctx, core.CalendarKey(1, core.KindPayment), core.MappedEvent{EventID: "evt-1", Signature: "alt"})
	sink := fakes.NewFakeCalendarSink()
	s := NewSyncer(repo, mapping, sink, fakes.NewFakeClock(date2("2026-01-10")))

	res, err := s.Sync(ctx)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Updated != 1 || res.Created != 0 {
		t.Errorf("erwartet 1 Update, bekommen %+v", res)
	}
	m, _ := mapping.List(ctx)
	if m[core.CalendarKey(1, core.KindPayment)].EventID != "evt-1" {
		t.Errorf("Event-ID changed unexpectedly: %+v", m[core.CalendarKey(1, core.KindPayment)])
	}
	if m[core.CalendarKey(1, core.KindPayment)].Signature == "alt" {
		t.Error("Signatur wurde nicht aktualisiert")
	}
}

func TestSyncDeletesOrphans(t *testing.T) {
	repo := fakes.NewFakeContractRepo() // keine Verträge
	mapping := fakes.NewFakeCalendarMappingRepo()
	ctx := context.Background()
	_ = mapping.Set(ctx, "99:payment", core.MappedEvent{EventID: "evt-99", Signature: "x"})
	sink := fakes.NewFakeCalendarSink()
	s := NewSyncer(repo, mapping, sink, fakes.NewFakeClock(date2("2026-01-10")))

	res, err := s.Sync(ctx)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Deleted != 1 {
		t.Errorf("erwartet 1 Delete, bekommen %+v", res)
	}
	if len(sink.Deletes) != 1 || sink.Deletes[0] != "evt-99" {
		t.Errorf("sink.Deletes falsch: %v", sink.Deletes)
	}
	m, _ := mapping.List(ctx)
	if len(m) != 0 {
		t.Errorf("Mapping nicht geleert: %v", m)
	}
}

// selectiveSink lässt genau den failAt-ten Upsert-Aufruf scheitern.
type selectiveSink struct {
	*fakes.FakeCalendarSink
	calls  int
	failAt int
}

func (s *selectiveSink) Upsert(ctx context.Context, ev core.CalendarEvent, eventID string) (string, error) {
	s.calls++
	if s.calls == s.failAt {
		return "", errors.New("kotzt")
	}
	return s.FakeCalendarSink.Upsert(ctx, ev, eventID)
}

func TestSyncPartialFailureContinues(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(activeContract(1, "A", date2("2026-02-01")))
	repo.Seed(activeContract(2, "B", date2("2026-03-01")))
	mapping := fakes.NewFakeCalendarMappingRepo()
	sink := &selectiveSink{FakeCalendarSink: fakes.NewFakeCalendarSink(), failAt: 1}
	s := NewSyncer(repo, mapping, sink, fakes.NewFakeClock(date2("2026-01-10")))

	res, err := s.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Created != 1 {
		t.Errorf("erwartet 1 erfolgreichen Create, bekommen %+v", res)
	}
	m, _ := mapping.List(context.Background())
	if len(m) != 1 {
		t.Errorf("erwartet 1 Mapping-Eintrag (nur Erfolg), bekommen %d", len(m))
	}
}

func TestSyncEmpty(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	s := NewSyncer(repo, fakes.NewFakeCalendarMappingRepo(), fakes.NewFakeCalendarSink(), fakes.NewFakeClock(date2("2026-01-10")))
	res, err := s.Sync(context.Background())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Created+res.Updated+res.Deleted != 0 {
		t.Errorf("erwartet Nulloperation, bekommen %+v", res)
	}
}

func TestSyncListErrorPropagates(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Err = errors.New("kaputt")
	s := NewSyncer(repo, fakes.NewFakeCalendarMappingRepo(), fakes.NewFakeCalendarSink(), fakes.NewFakeClock(date2("2026-01-10")))
	if _, err := s.Sync(context.Background()); err == nil {
		t.Error("erwartet error bei List-Fehler")
	}
}
