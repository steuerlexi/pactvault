// Package calendar orchestriert den Google-Kalender-Sync (REQ-113):
// Contracts lesen → Soll-Events berechnen → reconcilieren → an Sink und
// Mapping anwenden. Fehler am einzelnen Event werden geloggt und bremsen
// den restlichen Sync nicht (Best Effort).
package calendar

import (
	"context"
	"fmt"
	"log"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Syncer verbindet ContractRepo, Mapping, Sink und Uhr.
type Syncer struct {
	repo    core.ContractRepo
	mapping core.CalendarMappingRepo
	sink    core.CalendarSink
	clock   core.Clock
}

// NewSyncer erzeugt den Syncer.
func NewSyncer(repo core.ContractRepo, mapping core.CalendarMappingRepo, sink core.CalendarSink, clock core.Clock) *Syncer {
	return &Syncer{repo: repo, mapping: mapping, sink: sink, clock: clock}
}

// SyncResult zählt die angewendeten Operationen (nur erfolgreiche).
type SyncResult struct {
	Created int
	Updated int
	Deleted int
}

// Sync führt einen kompletten Abgleich durch und gibt die Zählung zurück.
// Fehler beim Lesen (List/Mappings) werden durchgereicht; Fehler am
// einzelnen Event werden geloggt und übersprungen.
func (s *Syncer) Sync(ctx context.Context) (SyncResult, error) {
	contracts, err := s.repo.List(ctx, core.Filter{})
	if err != nil {
		return SyncResult{}, fmt.Errorf("calendar: list: %w", err)
	}
	desired := core.DesiredCalendarEvents(contracts, s.clock.Now())

	existing, err := s.mapping.List(ctx)
	if err != nil {
		return SyncResult{}, fmt.Errorf("calendar: mapping list: %w", err)
	}
	plan := core.ReconcileCalendar(desired, existing)

	// Reverse-Lookup für Deletes: Event-ID → Mapping-Key.
	rev := make(map[string]string, len(existing))
	for key, m := range existing {
		rev[m.EventID] = key
	}

	var res SyncResult
	for _, ev := range plan.Create {
		id, err := s.sink.Upsert(ctx, ev, "")
		if err != nil {
			log.Printf("calendar: create failed for contract %d: %v", ev.ContractID, err)
			continue
		}
		s.setMapping(ctx, ev, id)
		res.Created++
	}
	for _, u := range plan.Update {
		id, err := s.sink.Upsert(ctx, u.Event, u.EventID)
		if err != nil {
			log.Printf("calendar: update failed for contract %d: %v", u.Event.ContractID, err)
			continue
		}
		if id == "" {
			id = u.EventID
		}
		s.setMapping(ctx, u.Event, id)
		res.Updated++
	}
	for _, eventID := range plan.Delete {
		if err := s.sink.Delete(ctx, eventID); err != nil {
			log.Printf("calendar: delete failed for %s: %v", eventID, err)
			continue
		}
		if key, ok := rev[eventID]; ok {
			if err := s.mapping.Delete(ctx, key); err != nil {
				log.Printf("calendar: mapping delete failed for %s: %v", key, err)
			}
		}
		res.Deleted++
	}
	return res, nil
}

// setMapping schreibt den Mapping-Eintrag (Fehler nur Log).
func (s *Syncer) setMapping(ctx context.Context, ev core.CalendarEvent, eventID string) {
	key := core.CalendarKey(ev.ContractID, ev.Kind)
	mapped := core.MappedEvent{EventID: eventID, Signature: core.EventSignature(ev)}
	if err := s.mapping.Set(ctx, key, mapped); err != nil {
		log.Printf("calendar: mapping set failed for %s: %v", key, err)
	}
}
