package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// AttachmentRepo persistiert Anhang-Metadaten in der Tabelle attachments
// (REQ-115/118). Dateien selbst liegen im FileStore (adapters/files).
type AttachmentRepo struct {
	db *sql.DB
}

// Compile-Check: Repo implementiert den Port.
var _ core.AttachmentRepo = (*AttachmentRepo)(nil)

// NewAttachmentRepo erzeugt das Repo auf geöffneter DB.
func NewAttachmentRepo(db *sql.DB) *AttachmentRepo {
	return &AttachmentRepo{db: db}
}

const attachmentColumns = `id, contract_id, filename, stored_name, content_type, size, created_at`

// scanAttachment liest eine Zeile in core.Attachment.
func scanAttachment(row interface{ Scan(...any) error }) (core.Attachment, error) {
	var a core.Attachment
	var createdAt string
	err := row.Scan(&a.ID, &a.ContractID, &a.Filename, &a.StoredName,
		&a.ContentType, &a.Size, &createdAt)
	if err != nil {
		return core.Attachment{}, err
	}
	a.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return a, nil
}

// ListByContract liefert die Anhänge eines Vertrags, sortiert nach ID.
func (r *AttachmentRepo) ListByContract(ctx context.Context, contractID int64) ([]core.Attachment, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+attachmentColumns+` FROM attachments WHERE contract_id = ? ORDER BY id ASC`,
		contractID)
	if err != nil {
		return nil, fmt.Errorf("list attachments: %w", err)
	}
	defer rows.Close()
	var out []core.Attachment
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Get liefert einen Anhang per ID.
func (r *AttachmentRepo) Get(ctx context.Context, id int64) (core.Attachment, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+attachmentColumns+` FROM attachments WHERE id = ?`, id)
	a, err := scanAttachment(row)
	if err == sql.ErrNoRows {
		return core.Attachment{}, core.ErrNotFound
	}
	if err != nil {
		return core.Attachment{}, fmt.Errorf("get attachment: %w", err)
	}
	return a, nil
}

// Create legt einen Anhang an (created_at wird gesetzt, ID zurückgegeben).
func (r *AttachmentRepo) Create(ctx context.Context, a core.Attachment) (core.Attachment, error) {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO attachments (contract_id, filename, stored_name, content_type, size, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		a.ContractID, a.Filename, a.StoredName, a.ContentType, a.Size,
		a.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return core.Attachment{}, fmt.Errorf("create attachment: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return core.Attachment{}, fmt.Errorf("create attachment lastid: %w", err)
	}
	a.ID = id
	return a, nil
}

// Delete entfernt einen Anhang; Unbekanntes → ErrNotFound.
func (r *AttachmentRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM attachments WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete attachment: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete attachment rows: %w", err)
	}
	if n == 0 {
		return core.ErrNotFound
	}
	return nil
}

// CountsByContract zählt die Anhänge je Vertrags-ID in einem Query
// (GROUP BY — kein n+1, REQ-119).
func (r *AttachmentRepo) CountsByContract(ctx context.Context, contractIDs []int64) (map[int64]int, error) {
	out := map[int64]int{}
	if len(contractIDs) == 0 {
		return out, nil
	}
	placeholders := make([]string, len(contractIDs))
	args := make([]any, len(contractIDs))
	for i, id := range contractIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT contract_id, COUNT(*) FROM attachments WHERE contract_id IN (`+
			strings.Join(placeholders, ",")+`) GROUP BY contract_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("count attachments: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// DeleteByContract entfernt alle Anhänge eines Vertrags (Kaskade, REQ-118)
// und liefert ihre Metadaten zurück.
func (r *AttachmentRepo) DeleteByContract(ctx context.Context, contractID int64) ([]core.Attachment, error) {
	deleted, err := r.ListByContract(ctx, contractID)
	if err != nil {
		return nil, err
	}
	if len(deleted) == 0 {
		return nil, nil
	}
	if _, err := r.db.ExecContext(ctx, `DELETE FROM attachments WHERE contract_id = ?`, contractID); err != nil {
		return nil, fmt.Errorf("delete attachments by contract: %w", err)
	}
	return deleted, nil
}
