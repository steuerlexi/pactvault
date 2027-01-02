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
    notice_months         INTEGER NOT NULL DEFAULT 0,
    last_cancellation_reminder_date TEXT,
    created_at          TEXT    NOT NULL,
    updated_at          TEXT    NOT NULL,
    attributes          TEXT    NOT NULL DEFAULT '[]'
);
CREATE INDEX IF NOT EXISTS idx_contracts_category ON contracts(category);
CREATE INDEX IF NOT EXISTS idx_contracts_status ON contracts(status);
CREATE TABLE IF NOT EXISTS categories (
    name  TEXT PRIMARY KEY,
    icon  TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS calendar_sync (
    key       TEXT PRIMARY KEY,
    event_id  TEXT NOT NULL,
    signature TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS attachments (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    contract_id INTEGER NOT NULL,
    filename    TEXT    NOT NULL,
    stored_name TEXT    NOT NULL UNIQUE,
    content_type TEXT   NOT NULL DEFAULT '',
    size        INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_attachments_contract ON attachments(contract_id);
`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	// Idempotente Spalten-Migration für BestandsDBs (REQ-098).
	if err := migrateContractAttributes(db); err != nil {
		return err
	}
	// Idempotente Spalten-Migration für BestandsDBs vor Phase L (REQ-105/107).
	if err := migrateContractCancellation(db); err != nil {
		return err
	}
	return nil
}

// migrateContractAttributes fügt die attributes-Spalte hinzu, falls sie fehlt
// (Legacy-DBs vor Phase I). Idempotent: vorhandene Spalte → No-op.
func migrateContractAttributes(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(contracts)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == "attributes" {
			return nil // bereits vorhanden
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE contracts ADD COLUMN attributes TEXT NOT NULL DEFAULT '[]'`)
	return err
}

// migrateContractCancellation fügt notice_months und
// last_cancellation_reminder_date hinzu, falls sie fehlen (Legacy-DBs vor
// Phase L, REQ-105/107). Idempotent: vorhandene Spalten → No-op.
func migrateContractCancellation(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(contracts)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	hasNotice, hasLastCancel := false, false
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		switch name {
		case "notice_months":
			hasNotice = true
		case "last_cancellation_reminder_date":
			hasLastCancel = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasNotice {
		if _, err := db.Exec(`ALTER TABLE contracts ADD COLUMN notice_months INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	if !hasLastCancel {
		if _, err := db.Exec(`ALTER TABLE contracts ADD COLUMN last_cancellation_reminder_date TEXT`); err != nil {
			return err
		}
	}
	return nil
}
