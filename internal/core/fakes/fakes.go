// Package fakes enthält Fake-Implementierungen der core-Ports für Tests.
// Sie ermöglichen Tests ohne echte DB, Netzwerk oder Uhr (REQ-091, REQ-092).
package fakes

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Compile-Checks: Die Fakes implementieren die Ports.
var (
	_ core.ContractRepo = (*FakeContractRepo)(nil)
	_ core.CategoryRepo = (*FakeCategoryRepo)(nil)
	_ core.Notifier     = (*FakeNotifier)(nil)
	_ core.Clock        = (*FakeClock)(nil)
	_ core.SessionStore = (*FakeSessionStore)(nil)
)

// FakeContractRepo ist ein In-Memory-ContractRepo mit Filterlogik.
type FakeContractRepo struct {
	mu        sync.Mutex
	contracts map[int64]core.Contract
	nextID    int64
	Err       error // wenn gesetzt, geben alle Operationen diesen Fehler zurück
}

// NewFakeContractRepo erzeugt ein leeres Fake-Repo.
func NewFakeContractRepo() *FakeContractRepo {
	return &FakeContractRepo{contracts: map[int64]core.Contract{}, nextID: 1}
}

// List liefert gefilterte Contracts, aufsteigend nach ID.
func (f *FakeContractRepo) List(_ context.Context, filt core.Filter) ([]core.Contract, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	out := []core.Contract{}
	for _, c := range f.contracts {
		if filt.Category != "" && c.Category != filt.Category {
			continue
		}
		if filt.Status != "" && string(c.Status) != filt.Status {
			continue
		}
		if filt.Query != "" {
			q := strings.ToLower(filt.Query)
			if !strings.Contains(strings.ToLower(c.Name), q) &&
				!strings.Contains(strings.ToLower(c.Provider), q) {
				continue
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Get liefert einen Contract oder core.ErrNotFound.
func (f *FakeContractRepo) Get(_ context.Context, id int64) (core.Contract, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return core.Contract{}, f.Err
	}
	c, ok := f.contracts[id]
	if !ok {
		return core.Contract{}, core.ErrNotFound
	}
	return c, nil
}

// Create fügt einen Contract hinzu und vergibt eine ID.
func (f *FakeContractRepo) Create(_ context.Context, c core.Contract) (core.Contract, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return core.Contract{}, f.Err
	}
	c.ID = f.nextID
	f.nextID++
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	f.contracts[c.ID] = c
	return c, nil
}

// Update ersetzt einen vorhandenen Contract.
func (f *FakeContractRepo) Update(_ context.Context, c core.Contract) (core.Contract, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return core.Contract{}, f.Err
	}
	existing, ok := f.contracts[c.ID]
	if !ok {
		return core.Contract{}, core.ErrNotFound
	}
	c.CreatedAt = existing.CreatedAt // created_at bleibt erhalten (wie beim SQL-Reload)
	c.UpdatedAt = time.Now()
	f.contracts[c.ID] = c
	return c, nil
}

// Delete entfernt einen Contract.
func (f *FakeContractRepo) Delete(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	if _, ok := f.contracts[id]; !ok {
		return core.ErrNotFound
	}
	delete(f.contracts, id)
	return nil
}

// MarkReminded setzt das interne Reminder-Datum.
func (f *FakeContractRepo) MarkReminded(_ context.Context, id int64, day time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	c, ok := f.contracts[id]
	if !ok {
		return core.ErrNotFound
	}
	d := day
	c.LastReminderDate = &d
	f.contracts[id] = c
	return nil
}

// MarkCancellationReminded setzt die Idempotenz der Kündigungs-Erinnerung
// (unabhängig von MarkReminded, REQ-107).
func (f *FakeContractRepo) MarkCancellationReminded(_ context.Context, id int64, day time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	c, ok := f.contracts[id]
	if !ok {
		return core.ErrNotFound
	}
	d := day
	c.LastCancellationReminderDate = &d
	f.contracts[id] = c
	return nil
}

// Seed fügt einen Contract direkt hinzu (für Tests).
func (f *FakeContractRepo) Seed(c core.Contract) core.Contract {
	f.mu.Lock()
	defer f.mu.Unlock()
	if c.ID == 0 {
		c.ID = f.nextID
		f.nextID++
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now()
	}
	if c.UpdatedAt.IsZero() {
		c.UpdatedAt = time.Now()
	}
	f.contracts[c.ID] = c
	return c
}

// FakeCategoryRepo ist ein In-Memory-CategoryRepo.
type FakeCategoryRepo struct {
	mu         sync.Mutex
	categories map[string]core.Category
	Err        error
}

// NewFakeCategoryRepo erzeugt ein leeres Kategorie-Fake.
func NewFakeCategoryRepo() *FakeCategoryRepo {
	return &FakeCategoryRepo{categories: map[string]core.Category{}}
}

// List liefert alle Kategorien, alphabetisch sortiert.
func (f *FakeCategoryRepo) List(_ context.Context) ([]core.Category, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	out := []core.Category{}
	for _, c := range f.categories {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Upsert legt eine Kategorie an oder ersetzt sie.
func (f *FakeCategoryRepo) Upsert(_ context.Context, c core.Category) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.categories[c.Name] = c
	return nil
}

// FakeNotifier sammelt gesendete Nachrichten.
type FakeNotifier struct {
	mu       sync.Mutex
	Messages []core.Message
	Err      error
}

// Notify speichert die Nachricht (oder gibt Err zurück).
func (f *FakeNotifier) Notify(_ context.Context, m core.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Messages = append(f.Messages, m)
	return nil
}

// Count gibt die Anzahl gesendeter Nachrichten zurück.
func (f *FakeNotifier) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Messages)
}

// FakeClock ist eine steuerbare Uhr.
type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

// NewFakeClock erzeugt eine Uhr auf dem Zeitpunkt t.
func NewFakeClock(t time.Time) *FakeClock {
	return &FakeClock{now: t}
}

// Now gibt die aktuelle Fake-Zeit zurück.
func (f *FakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Set setzt die Uhrzeit.
func (f *FakeClock) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t
}

// Add verschiebt die Uhrzeit.
func (f *FakeClock) Add(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// FakeSessionStore verwaltet Tokens in-memory.
type FakeSessionStore struct {
	mu     sync.Mutex
	tokens map[string]time.Time
	Err    error
}

// NewFakeSessionStore erzeugt einen leeren Session-Store.
func NewFakeSessionStore() *FakeSessionStore {
	return &FakeSessionStore{tokens: map[string]time.Time{}}
}

// Create registriert ein Token mit Ablaufzeit.
func (f *FakeSessionStore) Create(token string, expiry time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.tokens[token] = expiry
	return nil
}

// Valid meldet, ob das Token noch gültig ist.
func (f *FakeSessionStore) Valid(token string, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	exp, ok := f.tokens[token]
	return ok && now.Before(exp)
}

// Delete entfernt ein Token.
func (f *FakeSessionStore) Delete(token string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.tokens, token)
}
