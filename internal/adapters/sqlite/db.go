// Package sqlite implementiert die core-Ports (ContractRepo, CategoryRepo)
// auf SQLite — als dünner Adapter ohne Geschäftslogik.
package sqlite

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go-Treiber, registriert als "sqlite" (kein CGO)
)

// Open öffnet (und legt bei Bedarf an) die SQLite-Datenbank und führt die
// Migration aus. path kann ":memory:" oder ein Dateipfad sein.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("sqlite open: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("sqlite ping: %w", err)
	}
	if err := Migrate(db); err != nil {
		return nil, fmt.Errorf("sqlite migrate: %w", err)
	}
	return db, nil
}

// Migrate führt idempotente Schema-Migrationen aus (REQ-083).
func Migrate(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS contracts (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT    NOT NULL,
    category            TEXT    NOT NULL,
    provider            TEXT    NOT NULL DEFAULT '',
    cost                REAL    NOT NULL CHECK (cost > 0),
    cycle               TEXT    NOT NULL,
    next_payment        TEXT,
    logo                TEXT    NOT NULL DEFAULT '',
    url                 TEXT    NOT NULL DEFAULT '',
    details             TEXT    NOT NULL DEFAULT '',
    status              TEXT    NOT NULL,
    last_reminder_date  TEXT,
    created_at          TEXT    NOT NULL,
    updated_at          TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_contracts_category ON contracts(category);
CREATE INDEX IF NOT EXISTS idx_contracts_status ON contracts(status);
CREATE TABLE IF NOT EXISTS categories (
    name  TEXT PRIMARY KEY,
    icon  TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT ''
);
`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	return nil
}
