package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Repo implementiert core.ContractRepo auf SQLite.
type Repo struct {
	db *sql.DB
}

// NewContractRepo erzeugt ein Contract-Repo.
func NewContractRepo(db *sql.DB) *Repo {
	return &Repo{db: db}
}

// Compile-Check: Repo erfüllt den Port.
var _ core.ContractRepo = (*Repo)(nil)

const contractCols = `id, name, category, provider, cost, cycle, next_payment,
	logo, url, details, status, last_reminder_date, notice_months,
	last_cancellation_reminder_date, created_at, updated_at, attributes`

// List liefert Contracts, gefiltert nach Kategorie/Status/Freitext (REQ-012..014).
func (r *Repo) List(ctx context.Context, f core.Filter) ([]core.Contract, error) {
	query := "SELECT " + contractCols + " FROM contracts"
	var conds []string
	var args []any
	if f.Category != "" {
		conds = append(conds, "category = ?")
		args = append(args, f.Category)
	}
	if f.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, f.Status)
	}
	if f.Query != "" {
		conds = append(conds, "(name LIKE ? OR provider LIKE ?)")
		q := "%" + f.Query + "%"
		args = append(args, q, q)
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY name COLLATE NOCASE ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list contracts: %w", err)
	}
	defer rows.Close()

	out := []core.Contract{}
	for rows.Next() {
		c, err := scanContract(rows)
		if err != nil {
			return nil, fmt.Errorf("scan contract: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list contracts rows: %w", err)
	}
	return out, nil
}

// Get liefert einen Contract oder core.ErrNotFound.
func (r *Repo) Get(ctx context.Context, id int64) (core.Contract, error) {
	row := r.db.QueryRowContext(ctx, "SELECT "+contractCols+" FROM contracts WHERE id = ?", id)
	c, err := scanContract(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.Contract{}, core.ErrNotFound
		}
		return core.Contract{}, fmt.Errorf("get contract: %w", err)
	}
	return c, nil
}

// Create legt einen Contract an und setzt ID + Zeitstempel.
func (r *Repo) Create(ctx context.Context, c core.Contract) (core.Contract, error) {
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO contracts (name, category, provider, cost, cycle, next_payment,
			logo, url, details, status, last_reminder_date, notice_months,
			last_cancellation_reminder_date, created_at, updated_at, attributes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, c.Category, c.Provider, c.Cost, string(c.Cycle), dateStr(c.NextPayment),
		c.Logo, c.URL, c.Details, string(c.Status), dateStr(c.LastReminderDate),
		c.NoticeMonths, dateStr(c.LastCancellationReminderDate),
		now.Format(time.RFC3339), now.Format(time.RFC3339), attrsJSON(c.Attributes),
	)
	if err != nil {
		return core.Contract{}, fmt.Errorf("create contract: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return core.Contract{}, fmt.Errorf("create contract lastid: %w", err)
	}
	c.ID = id
	return c, nil
}

// Update ersetzt einen vorhandenen Contract.
func (r *Repo) Update(ctx context.Context, c core.Contract) (core.Contract, error) {
	c.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE contracts SET name=?, category=?, provider=?, cost=?, cycle=?, next_payment=?,
			logo=?, url=?, details=?, status=?, last_reminder_date=?, notice_months=?,
			last_cancellation_reminder_date=?, updated_at=?, attributes=?
		 WHERE id=?`,
		c.Name, c.Category, c.Provider, c.Cost, string(c.Cycle), dateStr(c.NextPayment),
		c.Logo, c.URL, c.Details, string(c.Status), dateStr(c.LastReminderDate),
		c.NoticeMonths, dateStr(c.LastCancellationReminderDate),
		c.UpdatedAt.Format(time.RFC3339), attrsJSON(c.Attributes), c.ID,
	)
	if err != nil {
		return core.Contract{}, fmt.Errorf("update contract: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return core.Contract{}, fmt.Errorf("update contract rows: %w", err)
	}
	if n == 0 {
		return core.Contract{}, core.ErrNotFound
	}
	// Vollständigen, gespeicherten Contract zurückgeben (inkl. created_at).
	return r.Get(ctx, c.ID)
}

// Delete entfernt einen Contract.
func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM contracts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete contract: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete contract rows: %w", err)
	}
	if n == 0 {
		return core.ErrNotFound
	}
	return nil
}

// MarkReminded setzt das interne Reminder-Datum (REQ-053).
func (r *Repo) MarkReminded(ctx context.Context, id int64, day time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE contracts SET last_reminder_date = ? WHERE id = ?`,
		day.UTC().Format("2006-01-02"), id,
	)
	if err != nil {
		return fmt.Errorf("mark reminded: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("mark reminded rows: %w", err)
	}
	if n == 0 {
		return core.ErrNotFound
	}
	return nil
}

// MarkCancellationReminded setzt die Idempotenz der Kündigungs-Erinnerung
// (unabhängig von MarkReminded, REQ-107).
func (r *Repo) MarkCancellationReminded(ctx context.Context, id int64, day time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE contracts SET last_cancellation_reminder_date = ? WHERE id = ?`,
		day.UTC().Format("2006-01-02"), id,
	)
	if err != nil {
		return fmt.Errorf("mark cancellation reminded: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("mark cancellation reminded rows: %w", err)
	}
	if n == 0 {
		return core.ErrNotFound
	}
	return nil
}

// scanner ist die gemeinsame Schnitt von *sql.Row und *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// scanContract liest einen Contract aus einer Zeile.
func scanContract(row scanner) (core.Contract, error) {
	var (
		c            core.Contract
		cycle        string
		status       string
		nextPayment  sql.NullString
		lastReminder sql.NullString
		lastCancel   sql.NullString
		createdAt    string
		updatedAt    string
		attributes   string
	)
	err := row.Scan(
		&c.ID, &c.Name, &c.Category, &c.Provider, &c.Cost, &cycle,
		&nextPayment, &c.Logo, &c.URL, &c.Details, &status,
		&lastReminder, &c.NoticeMonths, &lastCancel, &createdAt, &updatedAt, &attributes,
	)
	if err != nil {
		return core.Contract{}, err
	}
	c.Cycle = core.Cycle(cycle)
	c.Status = core.Status(status)
	if nextPayment.Valid {
		if t, err := parseDate(nextPayment.String); err == nil {
			c.NextPayment = &t
		}
	}
	if lastReminder.Valid {
		if t, err := parseDate(lastReminder.String); err == nil {
			c.LastReminderDate = &t
		}
	}
	if lastCancel.Valid {
		if t, err := parseDate(lastCancel.String); err == nil {
			c.LastCancellationReminderDate = &t
		}
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	c.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	c.Attributes, err = parseAttrs(attributes)
	if err != nil {
		return core.Contract{}, err
	}
	return c, nil
}

// attrsJSON serialisiert Attributliste als JSON-Array ("[]" wenn leer).
func attrsJSON(attrs []core.Attribute) string {
	if len(attrs) == 0 {
		return "[]"
	}
	b, err := json.Marshal(attrs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// parseAttrs deserialisiert das Attribut-JSON ("" → leere Liste).
func parseAttrs(s string) ([]core.Attribute, error) {
	attrs := []core.Attribute{}
	if s == "" {
		return attrs, nil
	}
	if err := json.Unmarshal([]byte(s), &attrs); err != nil {
		return nil, fmt.Errorf("parse attributes: %w", err)
	}
	return attrs, nil
}

// dateStr konvertiert *time.Time in ein ISO-Datum (oder nil).
func dateStr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format("2006-01-02")
}

// parseDate parst ein ISO-Datum (YYYY-MM-DD).
func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}
