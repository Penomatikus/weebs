package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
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
	// Seasons is how many Seasons the Title has; 0 for a Movie, and for a
	// show only the secondary Catalogue lists, whose Seasons search doesn't
	// count.
	Seasons int
}

// SearchResults is what Search found.
type SearchResults struct {
	// Results are the Titles found, best match first.
	Results []SearchResult
	// Suggestions are names of anime the query may have meant to name, when
	// it found nothing, e.g. "Tokyo Ghoul" for "tokio gul". They are
	// queries in their own right.
	Suggestions []string
}

// Search finds Titles in the primary Catalogue, live, best match first, and
// names them in German where the secondary Catalogue can. The primary
// Catalogue lists one hit per Season; hits that are Seasons of the same Title
// are merged into one result for that Title, at the place of its best hit.
// Movies, specials and OVAs are Titles of their own, so they stay separate
// results even when they belong with a Title. Both Catalogues search
// fuzzily, so only hits the query matches are kept (see matchesQuery).
//
// The secondary Catalogue is searched for animated shows and movies at the
// same time. Those that are the listing of a result already found, by id or
// by name, are dropped; the rest, anime the primary Catalogue doesn't list,
// follow the primary Catalogue's results. Nothing is stored.
//
// When nothing is found, Search suggests the names of popular anime the
// query is most like, which may have been misspelled.
//
// It returns ErrCatalogueUnavailable when the primary Catalogue fails. When
// only the secondary Catalogue fails, the results are the primary's alone.
func (a *App) Search(ctx context.Context, query string) (SearchResults, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return SearchResults{}, nil
	}
	results, err := a.search(ctx, query)
	if err != nil {
		return SearchResults{}, err
	}
	if len(results) > 0 {
		return SearchResults{Results: results}, nil
	}
	return SearchResults{Suggestions: a.suggestions(ctx, query)}, nil
}

// search returns the Titles both Catalogues find for query that it matches.
func (a *App) search(ctx context.Context, query string) ([]SearchResult, error) {
	var others []catalogue.Show
	var wg sync.WaitGroup
	if a.secondary != nil {
		wg.Go(func() { others = a.searchSecondary(ctx, query) })
	}
	defer wg.Wait()

	hits, err := a.primary.Search(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
	}
	found, err := a.titlesOfHits(ctx, hits)
	if err != nil {
		return nil, err
	}
	words := queryWords(query)
	found = slices.DeleteFunc(found, func(f foundTitle) bool { return !matchesQuery(words, f.names) })
	listed := a.nameInGerman(ctx, found)
	results := make([]SearchResult, len(found))
	for i, f := range found {
		results[i] = newSearchResult(f.title)
		for _, n := range f.names {
			listed[nameKey(n)] = true
		}
	}

	wg.Wait()
	for _, show := range others {
		id := secondaryID(show)
		names := []string{show.Name, show.OriginalName}
		if !listed[id] && !listed[nameKey(show.Name)] && !listed[nameKey(show.OriginalName)] && matchesQuery(words, names) {
			results = append(results, newSearchResult(titlebuilder.BuildFromShow(id, show)))
		}
	}
	return results, nil
}

// searchSecondary returns the animated shows and movies the secondary
// Catalogue finds for query, or none when it fails.
func (a *App) searchSecondary(ctx context.Context, query string) []catalogue.Show {
	shows, err := a.secondary.SearchAnimation(ctx, query)
	if err != nil {
		slog.WarnContext(ctx, "secondary Catalogue search failed; using the primary alone", "err", err)
	}
	return shows
}

// foundTitle is a Title found through search hits, with the entries it was
// built from and the names of every hit that led to it.
type foundTitle struct {
	hitID   string
	entries []catalogue.Entry
	title   Title
	names   []string
}

// titlesOfHits builds the Title of each hit, skipping hits that are no Title
// at all. A hit that is a Season of a Title already found adds its names to
// that Title instead.
func (a *App) titlesOfHits(ctx context.Context, hits []catalogue.Entry) ([]foundTitle, error) {
	var found []foundTitle
	coveredBy := map[string]int{} // Seasons of Titles already found: entry id → index in found
	for _, hit := range hits {
		if i, ok := coveredBy[hit.ID]; ok {
			found[i].names = append(found[i].names, namesOf(hit)...)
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
			coveredBy[id] = len(found)
		}
		f.names = namesOf(hit)
		found = append(found, f)
	}
	return found, nil
}

// namesOf returns every name the primary Catalogue knows e by.
func namesOf(e catalogue.Entry) []string {
	return append([]string{e.Name, e.EnglishName}, e.AltNames...)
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
// the secondary Catalogue doesn't know keep their names. It returns the
// secondary Catalogue ids of the listings it found, as a set.
func (a *App) nameInGerman(ctx context.Context, found []foundTitle) map[string]bool {
	listed := map[string]bool{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := range found {
		wg.Go(func() {
			f := &found[i]
			show := a.findSecondary(ctx, f.title)
			if show == nil {
				return
			}
			mu.Lock()
			listed[secondaryID(*show)] = true
			mu.Unlock()
			if t, err := titlebuilder.Build(f.hitID, f.entries, show); err == nil {
				f.title = t
			}
		})
	}
	wg.Wait()
	return listed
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
