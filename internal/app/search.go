package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

// SearchResult is one Title found by Search.
type SearchResult struct {
	// ID is the Title's id, to pass to App.Title.
	ID string
	// Name is the Title's name, in German where the secondary Catalogue has
	// one.
	Name string
	// OriginalName is the Title's name in the primary Catalogue, usually
	// romaji.
	OriginalName string
	// CoverURL is the Title's cover art; empty when the Catalogue has none.
	CoverURL string
	// StartDate is when its first Season started, or the Movie was released,
	// as YYYY-MM-DD; empty when unknown.
	StartDate string
	// Movie is true for a Movie.
	Movie bool
	// Seasons is how many Seasons the Title has; 0 for a Movie.
	Seasons int
}

// Search finds Titles in the primary Catalogue, live, best match first, and
// names them in German where the secondary Catalogue can. The primary
// Catalogue lists one hit per Season; hits that are Seasons of the same Title
// are merged into one result for that Title, at the place of its best hit.
// Movies, specials and OVAs are Titles of their own, so they stay separate
// results even when they belong with a Title. Nothing is stored.
//
// It returns ErrCatalogueUnavailable when the primary Catalogue fails.
func (a *App) Search(ctx context.Context, query string) ([]SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	hits, err := a.primary.Search(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
	}
	found, err := a.titlesOfHits(ctx, hits)
	if err != nil {
		return nil, err
	}
	a.nameInGerman(ctx, found)
	results := make([]SearchResult, len(found))
	for i, f := range found {
		results[i] = newSearchResult(f.title)
	}
	return results, nil
}

// foundTitle is a Title found through a search hit, with the entries it was
// built from.
type foundTitle struct {
	hitID   string
	entries []catalogue.Entry
	title   Title
}

// titlesOfHits builds the Title of each hit, skipping hits that are Seasons
// of a Title already found and hits that are no Title at all.
func (a *App) titlesOfHits(ctx context.Context, hits []catalogue.Entry) ([]foundTitle, error) {
	var found []foundTitle
	covered := map[string]bool{} // Seasons of Titles already found, by entry id
	for _, hit := range hits {
		if covered[hit.ID] {
			continue
		}
		f, seasons, err := a.titleOfHit(ctx, hit)
		if errors.Is(err, ErrNoTitle) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, id := range seasons {
			covered[id] = true
		}
		found = append(found, f)
	}
	return found, nil
}

// titleOfHit builds the Title a search hit belongs to, without Episodes or
// Related Titles. For a Season it also returns the ids of every entry on the
// Title's chain that is a Season or a dropped recut of one, so later hits
// for them can be skipped.
func (a *App) titleOfHit(ctx context.Context, hit catalogue.Entry) (foundTitle, []string, error) {
	entries := []catalogue.Entry{hit}
	if titlebuilder.OnChain(hit) {
		chain, err := a.primary.FetchChain(ctx, hit.ID)
		if err != nil {
			return foundTitle{}, nil, primaryError(err)
		}
		entries = chain
	}
	t, err := titlebuilder.Build(hit.ID, entries, nil)
	if err != nil {
		return foundTitle{}, nil, buildError(err)
	}
	var seasons []string
	for _, e := range entries {
		if titlebuilder.OnChain(e) {
			seasons = append(seasons, e.ID)
		}
	}
	return foundTitle{hitID: hit.ID, entries: entries, title: t}, seasons, nil
}

// nameInGerman rebuilds each found Title with its listing in the secondary
// Catalogue, which names it in German, looking them up in parallel. Titles
// the secondary Catalogue doesn't know keep their names.
func (a *App) nameInGerman(ctx context.Context, found []foundTitle) {
	var wg sync.WaitGroup
	for i := range found {
		wg.Go(func() {
			f := &found[i]
			show := a.findSecondary(ctx, f.title)
			if show == nil {
				return
			}
			if t, err := titlebuilder.Build(f.hitID, f.entries, show); err == nil {
				f.title = t
			}
		})
	}
	wg.Wait()
}

// newSearchResult describes Title t.
func newSearchResult(t Title) SearchResult {
	return SearchResult{
		ID:           t.ID,
		Name:         t.Name,
		OriginalName: t.OriginalName,
		CoverURL:     t.CoverURL,
		StartDate:    t.StartDate,
		Movie:        t.Movie,
		Seasons:      len(t.Seasons),
	}
}
