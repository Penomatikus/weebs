package app

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// showcaseSize is how many of the most popular anime the Showcase shows.
const showcaseSize = 40

// showcaseLifetime is how long the Showcase is kept before the primary
// Catalogue is asked again.
const showcaseLifetime = 24 * time.Hour

// showcase is the App's copy of the Showcase.
type showcase struct {
	mu      sync.Mutex
	covers  []string
	fetched time.Time
}

// Showcase returns the cover art of the most popular anime in the primary
// Catalogue, most popular first, for the start page's background. It is
// fetched at most once a day; when the primary Catalogue fails, the last
// Showcase is kept.
//
// It returns ErrCatalogueUnavailable when the primary Catalogue fails and
// there is no earlier Showcase.
func (a *App) Showcase(ctx context.Context) ([]string, error) {
	s := &a.showcase
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.covers != nil && a.clock.Now().Sub(s.fetched) < showcaseLifetime {
		return slices.Clone(s.covers), nil
	}
	popular, err := a.primary.Popular(ctx, showcaseSize)
	if err != nil {
		if s.covers != nil {
			slog.WarnContext(ctx, "primary Catalogue failed; keeping the old Showcase", "err", err)
			return slices.Clone(s.covers), nil
		}
		return nil, fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
	}
	s.covers, s.fetched = coversOf(popular), a.clock.Now()
	return slices.Clone(s.covers), nil
}

// coversOf returns the cover URLs of entries, skipping entries without one.
func coversOf(entries []catalogue.Entry) []string {
	covers := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.CoverURL != "" {
			covers = append(covers, e.CoverURL)
		}
	}
	return covers
}
