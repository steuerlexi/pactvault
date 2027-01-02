package sqlite

import (
	"context"
	"database/sql"

	"github.com/steuerlexi/pactvault/internal/core"
)

// CalendarMappingRepo persistiert das Mapping Vertrag+Art → Google-Event-ID
// (+ Inhaltssignatur) in der Tabelle calendar_sync (REQ-111).
type CalendarMappingRepo struct {
	db *sql.DB
}

// Compile-Check: Repo implementiert den Port.
var _ core.CalendarMappingRepo = (*CalendarMappingRepo)(nil)

// NewCalendarMappingRepo erzeugt das Repo auf geöffneter DB.
func NewCalendarMappingRepo(db *sql.DB) *CalendarMappingRepo {
	return &CalendarMappingRepo{db: db}
}

// List liefert das komplette Mapping als Map.
func (r *CalendarMappingRepo) List(ctx context.Context) (map[string]core.MappedEvent, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT key, event_id, signature FROM calendar_sync`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]core.MappedEvent)
	for rows.Next() {
		var key string
		var m core.MappedEvent
		if err := rows.Scan(&key, &m.EventID, &m.Signature); err != nil {
			return nil, err
		}
		out[key] = m
	}
	return out, rows.Err()
}

// Set legt einen Eintrag an oder überschreibt ihn (Upsert).
func (r *CalendarMappingRepo) Set(ctx context.Context, key string, mapped core.MappedEvent) error {
	_, err := r.db.ExecContext(ctx, `
INSERT INTO calendar_sync (key, event_id, signature) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET event_id = excluded.event_id, signature = excluded.signature`,
		key, mapped.EventID, mapped.Signature)
	return err
}

// Delete entfernt einen Eintrag; unbekannte Keys sind kein Fehler.
func (r *CalendarMappingRepo) Delete(ctx context.Context, key string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM calendar_sync WHERE key = ?`, key)
	return err
}
