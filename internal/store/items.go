package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Status is where an item stands.
type Status string

const (
	StatusLow    Status = "low"    // running low
	StatusOut    Status = "out"    // finished
	StatusBought Status = "bought" // bought, off the list for now
)

// Valid reports whether s is one of the three states.
func (s Status) Valid() bool {
	return s == StatusLow || s == StatusOut || s == StatusBought
}

// MaxNameLength caps item names, in characters.
const MaxNameLength = 80

// RecentlyBought is how long bought items stay visible, so they can be put
// back on the list in one tap.
const RecentlyBought = 7 * 24 * time.Hour

var (
	ErrEmptyName = errors.New("item name is empty")
	ErrNotFound  = errors.New("item not found")
	ErrBadStatus = errors.New("invalid status")
)

// Actor is the family member doing something.
type Actor struct {
	Email string
	Name  string
}

// Item is one thing on the list.
type Item struct {
	ID                  int64
	Name                string
	Status              Status
	AddedByEmail        string
	AddedByName         string
	CreatedAt           time.Time
	StatusChangedByName string
	StatusChangedAt     time.Time
}

// Purchase is one recorded purchase.
type Purchase struct {
	ID            int64
	ItemID        sql.NullInt64
	ItemName      string
	BoughtByEmail string
	BoughtByName  string
	BoughtAt      time.Time
}

// CleanName collapses whitespace and trims the name to MaxNameLength characters.
func CleanName(raw string) string {
	name := strings.Join(strings.Fields(raw), " ")
	if utf8.RuneCountInString(name) > MaxNameLength {
		name = strings.TrimSpace(string([]rune(name)[:MaxNameLength]))
	}
	return name
}

const itemCols = `id, name, status, added_by_email, added_by_name, created_at, status_changed_by_name, status_changed_at`

type scanner interface{ Scan(...any) error }

func scanItem(r scanner) (Item, error) {
	var it Item
	var created, changed int64
	err := r.Scan(&it.ID, &it.Name, &it.Status, &it.AddedByEmail, &it.AddedByName, &created, &it.StatusChangedByName, &changed)
	it.CreatedAt = time.UnixMilli(created)
	it.StatusChangedAt = time.UnixMilli(changed)
	return it, err
}

// AddItem puts an item on the list as running low or out. If an item with the
// same name (ignoring case) already exists, it is moved to that state instead
// of being duplicated.
func (s *Store) AddItem(ctx context.Context, rawName string, status Status, by Actor, now time.Time) (Item, error) {
	if status != StatusLow && status != StatusOut {
		return Item{}, ErrBadStatus
	}
	name := CleanName(rawName)
	if name == "" {
		return Item{}, ErrEmptyName
	}
	existing, err := scanItem(s.db.QueryRowContext(ctx, `SELECT `+itemCols+` FROM items WHERE lower(name) = lower(?)`, name))
	switch {
	case err == nil:
		return s.SetStatus(ctx, existing.ID, status, by, now)
	case !errors.Is(err, sql.ErrNoRows):
		return Item{}, err
	}
	ms := now.UnixMilli()
	return scanItem(s.db.QueryRowContext(ctx,
		`INSERT INTO items (name, status, added_by_email, added_by_name, created_at, status_changed_by_name, status_changed_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING `+itemCols,
		name, status, by.Email, by.Name, ms, by.Name, ms))
}

// SetStatus moves an item to a new state. Marking it bought also records a
// purchase. Putting a bought item back on the list counts as adding it again,
// so "added by" follows whoever noticed it was missing this time.
func (s *Store) SetStatus(ctx context.Context, id int64, status Status, by Actor, now time.Time) (Item, error) {
	if !status.Valid() {
		return Item{}, ErrBadStatus
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()

	cur, err := scanItem(tx.QueryRowContext(ctx, `SELECT `+itemCols+` FROM items WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrNotFound
	} else if err != nil {
		return Item{}, err
	}
	if cur.Status == status {
		return cur, nil
	}

	ms := now.UnixMilli()
	var updated Item
	if cur.Status == StatusBought {
		updated, err = scanItem(tx.QueryRowContext(ctx,
			`UPDATE items SET status = ?, status_changed_by_name = ?, status_changed_at = ?,
			   added_by_email = ?, added_by_name = ?, created_at = ?
			 WHERE id = ? RETURNING `+itemCols,
			status, by.Name, ms, by.Email, by.Name, ms, id))
	} else {
		updated, err = scanItem(tx.QueryRowContext(ctx,
			`UPDATE items SET status = ?, status_changed_by_name = ?, status_changed_at = ? WHERE id = ? RETURNING `+itemCols,
			status, by.Name, ms, id))
	}
	if err != nil {
		return Item{}, err
	}
	if status == StatusBought {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO purchases (item_id, item_name, bought_by_email, bought_by_name, bought_at) VALUES (?, ?, ?, ?, ?)`,
			id, cur.Name, by.Email, by.Name, ms); err != nil {
			return Item{}, err
		}
	}
	return updated, tx.Commit()
}

// DeleteItem removes an item. Its purchase history is kept.
func (s *Store) DeleteItem(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM items WHERE id = ?`, id)
	return err
}

func (s *Store) listItems(ctx context.Context, query string, args ...any) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// ListNeeded returns what the house needs: out first, then running low,
// most recently changed first within each group.
func (s *Store) ListNeeded(ctx context.Context) ([]Item, error) {
	return s.listItems(ctx, `SELECT `+itemCols+` FROM items WHERE status IN ('out', 'low')
		ORDER BY CASE status WHEN 'out' THEN 0 ELSE 1 END, status_changed_at DESC, id DESC`)
}

// ListRecentlyBought returns items bought within RecentlyBought of now.
func (s *Store) ListRecentlyBought(ctx context.Context, now time.Time) ([]Item, error) {
	return s.listItems(ctx, `SELECT `+itemCols+` FROM items WHERE status = 'bought' AND status_changed_at >= ?
		ORDER BY status_changed_at DESC, id DESC`, now.Add(-RecentlyBought).UnixMilli())
}

// ListPurchases returns the whole purchase log, newest first.
func (s *Store) ListPurchases(ctx context.Context) ([]Purchase, error) {
	return s.RecentPurchases(ctx, -1)
}

// RecentPurchases returns up to limit purchases, newest first. A negative
// limit means all of them.
func (s *Store) RecentPurchases(ctx context.Context, limit int) ([]Purchase, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, item_id, item_name, bought_by_email, bought_by_name, bought_at
		FROM purchases ORDER BY bought_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Purchase
	for rows.Next() {
		var p Purchase
		var at int64
		if err := rows.Scan(&p.ID, &p.ItemID, &p.ItemName, &p.BoughtByEmail, &p.BoughtByName, &at); err != nil {
			return nil, err
		}
		p.BoughtAt = time.UnixMilli(at)
		out = append(out, p)
	}
	return out, rows.Err()
}
