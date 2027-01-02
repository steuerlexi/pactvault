package core

import (
	"context"
	"time"
)

// Filter steuert die Contract-Listenabfrage (REQ-012..014).
type Filter struct {
	Category string // leer = alle
	Status   string // leer = alle
	Query    string // Freitext über name/provider
}

// ContractRepo persistiert Contracts. Implementiert von adapters/sqlite.
type ContractRepo interface {
	List(ctx context.Context, f Filter) ([]Contract, error)
	Get(ctx context.Context, id int64) (Contract, error)
	Create(ctx context.Context, c Contract) (Contract, error)
	Update(ctx context.Context, c Contract) (Contract, error)
	Delete(ctx context.Context, id int64) error
	MarkReminded(ctx context.Context, id int64, day time.Time) error
	// MarkCancellationReminded setzt die Idempotenz der Kündigungs-Erinnerung
	// (unabhängig von MarkReminded, REQ-107).
	MarkCancellationReminded(ctx context.Context, id int64, day time.Time) error
}

// CategoryRepo persistiert benutzerdefinierte Kategorien (REQ-011).
type CategoryRepo interface {
	List(ctx context.Context) ([]Category, error)
	Upsert(ctx context.Context, c Category) error
}

// Notifier verschickt Fälligkeitserinnerungen (REQ-051).
type Notifier interface {
	Notify(ctx context.Context, m Message) error
}

// Message ist eine zu versendende Erinnerung.
type Message struct {
	Contract Contract
	DueDate  time.Time
	Text     string
}

// Clock liefert die aktuelle Zeit (fakebar für Tests, REQ-052).
type Clock interface {
	Now() time.Time
}

// SessionStore verwaltet Login-Sessions (REQ-041).
type SessionStore interface {
	Create(token string, expiry time.Time) error
	Valid(token string, now time.Time) bool
	Delete(token string)
}

// CalendarSink schreibt Kalender-Events in einen externen Kalender
// (REQ-112). Implementiert von adapters/gcal. Leere eventID = Neuanlage;
// die zurückgegebene ID ist die Remote-ID des Events.
type CalendarSink interface {
	Upsert(ctx context.Context, ev CalendarEvent, eventID string) (string, error)
	Delete(ctx context.Context, eventID string) error
}

// CalendarMappingRepo persistiert das Mapping Vertrag+Art → Event (REQ-111).
// Implementiert von adapters/sqlite.
type CalendarMappingRepo interface {
	List(ctx context.Context) (map[string]MappedEvent, error)
	Set(ctx context.Context, key string, mapped MappedEvent) error
	Delete(ctx context.Context, key string) error
}
