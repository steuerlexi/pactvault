package reminder

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Scheduler prüft periodisch auf fällige Verträge und verschickt Erinnerungen.
type Scheduler struct {
	repo      core.ContractRepo
	notifiers []core.Notifier
	clock     core.Clock
	days      int
	// cancelDays ist der Vorlauf für die Kündigungs-Deadline-Erinnerung
	// (REQ-107), unabhängig von days.
	cancelDays int
	interval   time.Duration
	// syncCalendar ist der optionale Kalender-Sync-Hook (REQ-113); nil = aus.
	syncCalendar func(ctx context.Context)
}

// NewScheduler erstellt einen Reminder-Scheduler.
func NewScheduler(repo core.ContractRepo, notifiers []core.Notifier, clock core.Clock, days, cancelDays int) *Scheduler {
	return &Scheduler{
		repo:       repo,
		notifiers:  notifiers,
		clock:      clock,
		days:       days,
		cancelDays: cancelDays,
		interval:   1 * time.Hour, // stündlich prüfen
	}
}

// WithCalendarSync registriert den optionalen Kalender-Sync-Hook (REQ-113).
// Der Hook wird am Ende jedes checkAndNotify-Laufs aufgerufen; Fehler
// loggt der Aufrufer selbst. Nil = deaktiviert.
func (s *Scheduler) WithCalendarSync(fn func(ctx context.Context)) *Scheduler {
	s.syncCalendar = fn
	return s
}

// Start startet den Scheduler als Goroutine. Er läuft bis ctx abgebrochen wird.
func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		// Sofort einmal prüfen beim Start
		s.checkAndNotify(ctx)

		for {
			select {
			case <-ctx.Done():
				log.Println("reminder: scheduler stopped")
				return
			case <-ticker.C:
				s.checkAndNotify(ctx)
			}
		}
	}()
}

// checkAndNotify prüft alle Contracts und verschickt Erinnerungen.
func (s *Scheduler) checkAndNotify(ctx context.Context) {
	now := s.clock.Now()

	contracts, err := s.repo.List(ctx, core.Filter{})
	if err != nil {
		log.Printf("reminder: list failed: %v", err)
		return
	}

	for _, c := range contracts {
		// Zahlungserinnerung (REQ-050..053).
		if core.NeedsReminder(c, now, s.days) {
			// Text für die Erinnerung bauen
			text := s.buildMessage(c, now)

			// Alle Notifier informieren
			msg := core.Message{
				Contract: c,
				DueDate:  *c.NextPayment,
				Text:     text,
			}

			for _, n := range s.notifiers {
				if err := n.Notify(ctx, msg); err != nil {
					log.Printf("reminder: notify failed for contract %d: %v", c.ID, err)
				}
			}

			// In DB markieren (heute erinnert)
			if err := s.repo.MarkReminded(ctx, c.ID, now); err != nil {
				log.Printf("reminder: mark reminded failed for contract %d: %v", c.ID, err)
			}

			log.Printf("reminder: sent for contract %d (%s)", c.ID, c.Name)
		}

		// Kündigungs-Erinnerung (REQ-107) — unabhängiger Check mit eigener
		// Idempotenz; Same-Tag beides möglich.
		if core.NeedsCancellationReminder(c, now, s.cancelDays) {
			deadline, ok := core.CancellationDeadline(c)
			if !ok {
				continue
			}
			text := s.buildCancellationMessage(c, now, deadline)

			msg := core.Message{
				Contract: c,
				DueDate:  deadline,
				Text:     text,
			}

			for _, n := range s.notifiers {
				if err := n.Notify(ctx, msg); err != nil {
					log.Printf("reminder: cancellation notify failed for contract %d: %v", c.ID, err)
				}
			}

			if err := s.repo.MarkCancellationReminded(ctx, c.ID, now); err != nil {
				log.Printf("reminder: mark cancellation reminded failed for contract %d: %v", c.ID, err)
			}

			log.Printf("reminder: cancellation sent for contract %d (%s)", c.ID, c.Name)
		}
	}

	// Kalender-Sync (REQ-113): Best Effort am Ende jedes Laufs.
	if s.syncCalendar != nil {
		s.syncCalendar(ctx)
	}
}

// buildMessage baut den Erinnerungstext.
func (s *Scheduler) buildMessage(c core.Contract, now time.Time) string {
	daysLeft := int(c.NextPayment.Sub(now).Hours() / 24)
	if daysLeft < 0 {
		daysLeft = 0
	}

	return fmt.Sprintf(
		"PactVault: %s (%s) ist am %s fällig (%.2f €/%s) — noch %d Tage",
		c.Name,
		c.Category,
		c.NextPayment.Format("02.01.2006"),
		c.Cost,
		c.Cycle,
		daysLeft,
	)
}

// buildCancellationMessage baut den Text der Kündigungs-Erinnerung (REQ-107).
func (s *Scheduler) buildCancellationMessage(c core.Contract, now time.Time, deadline time.Time) string {
	daysLeft := int(deadline.Sub(now).Hours() / 24)
	if daysLeft < 0 {
		daysLeft = 0
	}

	return fmt.Sprintf(
		"PactVault: %s (%s) — Kündigungsfrist endet am %s (%.2f €/%s) — noch %d Tage",
		c.Name,
		c.Category,
		deadline.Format("02.01.2006"),
		c.Cost,
		c.Cycle,
		daysLeft,
	)
}
