package catalogtest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// ErrDown is what a fake Catalogue returns from every call while it is Down.
var ErrDown = errors.New("catalogtest: catalogue is down")

// Kitsu is a fake primary Catalogue that knows only the recorded Kitsu
// fixtures. It answers like the Kitsu adapter would for every entry on a
// recorded chain; an entry only seen as a chain's neighbour is served on its
// own, as its relations were not recorded. Episodes and streaming links exist
// only where the recording fetched them: for the entry it was recorded for
// and its chain's TV and ONA entries.
type Kitsu struct {
	// Down makes every call fail with ErrDown, as if Kitsu were unreachable.
	Down bool
	// FuzzyHits are entries Search returns after its matches for every
	// query, as Kitsu's fuzzy search returns unrelated entries. They should
	// be movies or specials, which need no chain.
	FuzzyHits []catalogue.Entry
	// MorePopular are entries Popular ranks after the recorded ones, as if
	// Kitsu knew more anime than the fixtures.
	MorePopular []catalogue.Entry

	graphs [][]catalogue.Entry
}

// NewKitsu returns a Kitsu serving every recorded Kitsu fixture.
func NewKitsu() *Kitsu {
	k := &Kitsu{}
	for _, file := range fixtureFiles(kitsuSuffix) {
		entries, err := readEntries(file)
		if err != nil {
			panic(err)
		}
		k.graphs = append(k.graphs, entries)
	}
	return k
}

// Search returns every recorded entry whose name contains query, ignoring
// case, as Kitsu's search lists them: without relations or details.
func (k *Kitsu) Search(_ context.Context, query string) ([]catalogue.Entry, error) {
	if k.Down {
		return nil, ErrDown
	}
	query = strings.ToLower(query)
	seen := map[string]bool{}
	var hits []catalogue.Entry
	for _, g := range k.graphs {
		for _, e := range g {
			if !seen[e.ID] && strings.Contains(strings.ToLower(e.Name), query) {
				seen[e.ID] = true
				hits = append(hits, summary(e))
			}
		}
	}
	return append(hits, k.FuzzyHits...), nil
}

// Popular returns the entry each Kitsu fixture was recorded for, in fixture
// order, then MorePopular, at most n, as Kitsu lists them: without relations
// or details.
func (k *Kitsu) Popular(_ context.Context, n int) ([]catalogue.Entry, error) {
	if k.Down {
		return nil, ErrDown
	}
	popular := make([]catalogue.Entry, 0, len(k.graphs)+len(k.MorePopular))
	for _, g := range k.graphs {
		popular = append(popular, summary(g[0]))
	}
	popular = append(popular, k.MorePopular...)
	return popular[:min(n, len(popular))], nil
}

// FetchChain returns the recorded chain that entry id is on, without
// details.
func (k *Kitsu) FetchChain(_ context.Context, id string) ([]catalogue.Entry, error) {
	if k.Down {
		return nil, ErrDown
	}
	if g := k.graphOf(id); g != nil {
		chain := chainOf(g)
		for i := range chain {
			chain[i] = withRelations(chain[i])
		}
		return chain, nil
	}
	if e, ok := k.neighbour(id); ok {
		return []catalogue.Entry{e}, nil
	}
	return nil, notFound(id)
}

// FetchGraph returns the recorded graph that entry id is on.
func (k *Kitsu) FetchGraph(_ context.Context, id string) ([]catalogue.Entry, error) {
	if k.Down {
		return nil, ErrDown
	}
	if g := k.graphOf(id); g != nil {
		return clone(g), nil
	}
	if e, ok := k.neighbour(id); ok {
		return []catalogue.Entry{e}, nil
	}
	return nil, notFound(id)
}

// graphOf returns the recorded graph whose chain holds id, preferring the
// one recorded for id itself; nil when there is none.
func (k *Kitsu) graphOf(id string) []catalogue.Entry {
	var found []catalogue.Entry
	for _, g := range k.graphs {
		if g[0].ID == id {
			return g
		}
		if found == nil && hasEntry(chainOf(g), id) {
			found = g
		}
	}
	return found
}

// neighbour returns entry id as recorded next to some chain.
func (k *Kitsu) neighbour(id string) (catalogue.Entry, bool) {
	for _, g := range k.graphs {
		for _, e := range g {
			if e.ID == id {
				return summary(e), true
			}
		}
	}
	return catalogue.Entry{}, false
}

// chainOf returns the entries of g reachable from g[0], the entry it was
// recorded for, through sequel and prequel relations.
func chainOf(g []catalogue.Entry) []catalogue.Entry {
	byID := map[string]catalogue.Entry{}
	for _, e := range g {
		byID[e.ID] = e
	}
	chain := []catalogue.Entry{g[0]}
	onChain := map[string]bool{g[0].ID: true}
	for i := 0; i < len(chain); i++ {
		for _, r := range chain[i].Relations {
			next, ok := byID[r.ID]
			if ok && !onChain[r.ID] && (r.Role == catalogue.RoleSequel || r.Role == catalogue.RolePrequel) {
				onChain[r.ID] = true
				chain = append(chain, next)
			}
		}
	}
	return chain
}

func hasEntry(entries []catalogue.Entry, id string) bool {
	for _, e := range entries {
		if e.ID == id {
			return true
		}
	}
	return false
}

// summary is e as a search hit or a chain's neighbour: no relations or
// details.
func summary(e catalogue.Entry) catalogue.Entry {
	e = withRelations(e)
	e.Relations = nil
	return e
}

// withRelations is e as a chain entry without details.
func withRelations(e catalogue.Entry) catalogue.Entry {
	e.Detailed, e.Episodes, e.Streaming = false, nil, nil
	return e
}

// clone copies g deeply enough that callers can change it.
func clone(g []catalogue.Entry) []catalogue.Entry {
	out := make([]catalogue.Entry, len(g))
	for i, e := range g {
		e.Relations = append([]catalogue.Relation(nil), e.Relations...)
		e.Episodes = append([]catalogue.Episode(nil), e.Episodes...)
		e.Streaming = append([]catalogue.StreamingLink(nil), e.Streaming...)
		out[i] = e
	}
	return out
}

func notFound(id string) error {
	return fmt.Errorf("catalogtest: anime %s: %w", id, catalogue.ErrNotFound)
}

// TMDB is a fake secondary Catalogue that knows only the recorded TMDB
// fixtures.
type TMDB struct {
	// Down makes every call fail with ErrDown, as if TMDB were unreachable.
	Down bool

	shows  []catalogue.Show
	movies []catalogue.Show
}

// NewTMDB returns a TMDB serving every recorded TMDB fixture.
func NewTMDB() *TMDB {
	return &TMDB{shows: readShows(showSuffix), movies: readShows(movieSuffix)}
}

func readShows(suffix string) []catalogue.Show {
	var shows []catalogue.Show
	for _, file := range fixtureFiles(suffix) {
		show, err := readShow(file)
		if err != nil {
			panic(err)
		}
		shows = append(shows, show)
	}
	return shows
}

// FindShow returns the recorded TV show that first aired within a day of
// firstAired, as TMDB's search lists it: without seasons or streaming.
// Unlike TMDB it ignores name: the recorded shows' dates are distinct.
func (t *TMDB) FindShow(_ context.Context, name, firstAired string) (catalogue.Show, error) {
	if t.Down {
		return catalogue.Show{}, ErrDown
	}
	show, ok := airedOn(t.shows, firstAired)
	if !ok {
		return catalogue.Show{}, fmt.Errorf("catalogtest: no show %q first aired %s: %w", name, firstAired, catalogue.ErrNotFound)
	}
	return searchHit(show), nil
}

// FindMovie returns the recorded movie released within a day of released,
// as TMDB's search lists it: without runtime or streaming. Like FindShow it
// ignores name.
func (t *TMDB) FindMovie(_ context.Context, name, released string) (catalogue.Show, error) {
	if t.Down {
		return catalogue.Show{}, ErrDown
	}
	movie, ok := airedOn(t.movies, released)
	if !ok {
		return catalogue.Show{}, fmt.Errorf("catalogtest: no movie %q released %s: %w", name, released, catalogue.ErrNotFound)
	}
	return searchHit(movie), nil
}

// SearchAnimation returns every recorded show and movie whose German or
// original name contains query, ignoring case, shows first, as TMDB's search
// lists them. All recordings are animated.
func (t *TMDB) SearchAnimation(_ context.Context, query string) ([]catalogue.Show, error) {
	if t.Down {
		return nil, ErrDown
	}
	query = strings.ToLower(query)
	var hits []catalogue.Show
	for _, s := range slices.Concat(t.shows, t.movies) {
		if strings.Contains(strings.ToLower(s.Name), query) || strings.Contains(strings.ToLower(s.OriginalName), query) {
			hits = append(hits, searchHit(s))
		}
	}
	return hits, nil
}

// FetchShow returns the recorded TV show id.
func (t *TMDB) FetchShow(_ context.Context, id int) (catalogue.Show, error) {
	if t.Down {
		return catalogue.Show{}, ErrDown
	}
	for _, s := range t.shows {
		if s.ID == id {
			seasons := make([]catalogue.ShowSeason, len(s.Seasons))
			for i, season := range s.Seasons {
				season.Episodes = slices.Clone(season.Episodes)
				seasons[i] = season
			}
			s.Seasons = seasons
			s.Streaming = slices.Clone(s.Streaming)
			return s, nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("catalogtest: show %d: %w", id, catalogue.ErrNotFound)
}

// FetchMovie returns the recorded movie id.
func (t *TMDB) FetchMovie(_ context.Context, id int) (catalogue.Show, error) {
	if t.Down {
		return catalogue.Show{}, ErrDown
	}
	for _, m := range t.movies {
		if m.ID == id {
			m.Streaming = slices.Clone(m.Streaming)
			return m, nil
		}
	}
	return catalogue.Show{}, fmt.Errorf("catalogtest: movie %d: %w", id, catalogue.ErrNotFound)
}

// ProviderLogos returns the logos of the streaming services in the
// recordings.
func (t *TMDB) ProviderLogos(_ context.Context) (map[string]string, error) {
	if t.Down {
		return nil, ErrDown
	}
	logos := map[string]string{}
	for _, s := range slices.Concat(t.shows, t.movies) {
		for _, l := range s.Streaming {
			if l.LogoURL != "" {
				logos[l.Site] = l.LogoURL
			}
		}
	}
	return logos, nil
}

// searchHit is s as TMDB's search lists it.
func searchHit(s catalogue.Show) catalogue.Show {
	s.Seasons, s.Runtime, s.Streaming = nil, 0, nil
	return s
}

// airedOn returns the show among shows that first aired within a day of date.
func airedOn(shows []catalogue.Show, date string) (catalogue.Show, bool) {
	for _, s := range shows {
		if catalogue.WithinADay(s.FirstAirDate, date) {
			return s, true
		}
	}
	return catalogue.Show{}, false
}
