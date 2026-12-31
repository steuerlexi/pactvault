// Package core enthält die pure Domänenlogik von PactPilot.
//
// Wichtig: core/ darf keine IO-, Framework- oder DB-Imports haben. Alle
// Entscheidungen (Validierung, Kosten, Fälligkeit, Statistik) leben hier und
// werden von den adapters/ nur aufgerufen. Zeit kommt immer als Parameter.
package core

import (
	"errors"
	"strings"
	"time"
)

// Cycle beschreibt den Zahlungszyklus eines Contracts.
type Cycle string

const (
	CycleMonthly    Cycle = "monatlich"
	CycleQuarterly  Cycle = "vierteljaehrlich"
	CycleHalfYearly Cycle = "halbjahrlich"
	CycleYearly     Cycle = "jaehrlich"
)

// ValidCycles gibt alle gültigen Zyklen in stabiler Reihenfolge zurück.
func ValidCycles() []Cycle {
	return []Cycle{CycleMonthly, CycleQuarterly, CycleHalfYearly, CycleYearly}
}

// Valid meldet, ob c ein bekannter Zyklus ist.
func (c Cycle) Valid() bool {
	switch c {
	case CycleMonthly, CycleQuarterly, CycleHalfYearly, CycleYearly:
		return true
	}
	return false
}

// Months gibt die Zykluslänge in Monaten zurück.
func (c Cycle) Months() int {
	switch c {
	case CycleQuarterly:
		return 3
	case CycleHalfYearly:
		return 6
	case CycleYearly:
		return 12
	default:
		return 1
	}
}

// Status beschreibt den Zustand eines Contracts.
type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
	StatusPending   Status = "pending"
)

// ValidStatuses gibt alle gültigen Status in stabiler Reihenfolge zurück.
func ValidStatuses() []Status {
	return []Status{StatusActive, StatusCancelled, StatusPending}
}

// Valid meldet, ob s ein bekannter Status ist.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusCancelled, StatusPending:
		return true
	}
	return false
}

// Contract ist ein Vertrag / Abo.
type Contract struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Category         string     `json:"category"`
	Provider         string     `json:"provider"`
	Cost             float64    `json:"cost"`
	Cycle            Cycle      `json:"cycle"`
	NextPayment      *time.Time `json:"next_payment"`
	Logo             string     `json:"logo"`
	URL              string     `json:"url"`
	Details          string     `json:"details"`
	Status           Status     `json:"status"`
	LastReminderDate *time.Time `json:"-"` // intern (Reminder-Idempotenz)
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Validierungs- und Domain-Fehler (REQ-008).
var (
	ErrNotFound         = errors.New("nicht gefunden")
	ErrNameRequired     = errors.New("name ist erforderlich")
	ErrCategoryRequired = errors.New("category ist erforderlich")
	ErrCostPositive     = errors.New("cost muss größer als 0 sein")
	ErrInvalidCycle     = errors.New("ungültiger cycle")
	ErrInvalidStatus    = errors.New("ungültiger status")
)

// Validate prüft einen Contract gegen die Geschäftsregeln (REQ-001, REQ-008).
func Validate(c Contract) error {
	if strings.TrimSpace(c.Name) == "" {
		return ErrNameRequired
	}
	if strings.TrimSpace(c.Category) == "" {
		return ErrCategoryRequired
	}
	if c.Cost <= 0 {
		return ErrCostPositive
	}
	if !c.Cycle.Valid() {
		return ErrInvalidCycle
	}
	if !c.Status.Valid() {
		return ErrInvalidStatus
	}
	return nil
}
