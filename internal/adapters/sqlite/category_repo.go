package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/steuerlexi/pactpilot/internal/core"
)

// CategoryRepo implementiert core.CategoryRepo auf SQLite (nur benutzerdefinierte
// Kategorien; die Default-Kategorien leben in core.DefaultCategories).
type CategoryRepo struct {
	db *sql.DB
}

// NewCategoryRepo erzeugt ein Kategorie-Repo.
func NewCategoryRepo(db *sql.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

// Compile-Check: Repo erfüllt den Port.
var _ core.CategoryRepo = (*CategoryRepo)(nil)

// List liefert alle benutzerdefinierten Kategorien, alphabetisch sortiert.
func (r *CategoryRepo) List(ctx context.Context) ([]core.Category, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT name, icon, color FROM categories ORDER BY name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	out := []core.Category{}
	for rows.Next() {
		var c core.Category
		if err := rows.Scan(&c.Name, &c.Icon, &c.Color); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list categories rows: %w", err)
	}
	return out, nil
}

// Upsert legt eine Kategorie an oder ersetzt sie (REQ-011).
func (r *CategoryRepo) Upsert(ctx context.Context, c core.Category) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO categories (name, icon, color) VALUES (?, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET icon = excluded.icon, color = excluded.color`,
		c.Name, c.Icon, c.Color,
	)
	if err != nil {
		return fmt.Errorf("upsert category: %w", err)
	}
	return nil
}
