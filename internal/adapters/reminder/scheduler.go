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
	interval  time.Duration
}

// NewScheduler erstellt einen Reminder-Scheduler.
func NewScheduler(repo core.ContractRepo, notifiers []core.Notifier, clock core.Clock, days int) *Scheduler {
	return &Scheduler{
		repo:      repo,
		notifiers: notifiers,
		clock:     clock,
		days:      days,
		interval:  1 * time.Hour, // stündlich prüfen
	}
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
		if !core.NeedsReminder(c, now, s.days) {
			continue
		}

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
