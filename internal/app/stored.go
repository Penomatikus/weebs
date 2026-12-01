package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// weebs keeps its own copy of every Title in an Entry (ADR-0001): Group
// lists load from it and keep working when the Catalogue is down, and every
// Member sees the same Title. Until Refresh exists, a copy stays as it was
// stored.

// storedTitle returns weebs' copy of Title id; ok is false when there is
// none.
func (a *App) storedTitle(ctx context.Context, id string) (t Title, ok bool, err error) {
	var data []byte
	err = a.db.QueryRow(ctx, `SELECT data FROM titles WHERE id = $1`, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return Title{}, false, nil
	}
	if err != nil {
		return Title{}, false, fmt.Errorf("stored title: %w", err)
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return Title{}, false, fmt.Errorf("stored title %s: %w", id, err)
	}
	return t, true, nil
}

// titleForEntry returns the Title the Catalogue entry id belongs to, for
// adding to an Entry: weebs' copy when it has one, otherwise the Catalogue's,
// which it then stores.
func (a *App) titleForEntry(ctx context.Context, id string) (Title, error) {
	if t, ok, err := a.storedTitle(ctx, id); err != nil || ok {
		return t, err
	}
	t, err := a.Title(ctx, id)
	if err != nil {
		return Title{}, err
	}
	// A Season's id builds the Title known by its first Season's.
	if stored, ok, err := a.storedTitle(ctx, t.ID); err != nil || ok {
		return stored, err
	}
	data, err := json.Marshal(t)
	if err != nil {
		return Title{}, fmt.Errorf("store title %s: %w", t.ID, err)
	}
	_, err = a.db.Exec(ctx, `
		INSERT INTO titles (id, data, stored_at) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO NOTHING`, t.ID, data, a.clock.Now())
	if err != nil {
		return Title{}, fmt.Errorf("store title %s: %w", t.ID, err)
	}
	return t, nil
}
