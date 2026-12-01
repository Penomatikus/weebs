// Package titlebuilder assembles a Title from the Catalogue's separate
// per-season entries. It is a pure function over what the Kitsu adapter
// fetched (catalogue.Entry values) and is one of weebs' two test seams.
//
// The rules are described in docs/spec.md, "Building Titles from the
// Catalogue".
package titlebuilder

import (
	"errors"
	"fmt"
	"sort"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// Title is a whole anime: one or more Seasons, or a Movie.
type Title struct {
	// ID is the Kitsu id the Title is known by: its first Season's, or the
	// Movie's own. Selecting any Season of a Title yields the same ID.
	ID       string
	Name     string
	CoverURL string
	// Movie is true for a Title that has no Seasons and is watched in one go.
	Movie bool
	// Streaming is where a Movie can be watched. Seasons carry their own.
	Streaming []catalogue.StreamingLink
	Seasons   []Season
	Related   []RelatedTitle
}

// Season is one Catalogue entry's run of Episodes.
type Season struct {
	ID        string
	Name      string
	StartDate string // YYYY-MM-DD; may be a placeholder for announced Seasons
	CoverURL  string
	Episodes  []Episode
	Streaming []catalogue.StreamingLink
}

// Episode is one instalment of a Season, numbered from 1. Title and AirDate
// are empty when the Catalogue doesn't have them.
type Episode struct {
	Number  int
	Title   string
	AirDate string
}

// RelatedTitle points at a Movie, special or OVA connected to a Title. It is
// a Title in its own right, built separately when someone adds it.
type RelatedTitle struct {
	ID        string
	Name      string
	StartDate string
	CoverURL  string
	Movie     bool // false: a Title with a single Season
}

// ErrNotFound is returned when the selected entry isn't among the entries.
var ErrNotFound = errors.New("titlebuilder: selected entry not found")

// ErrNotATitle is returned when the selected entry can't be a Title, such as
// a music video.
var ErrNotATitle = errors.New("titlebuilder: entry is not a Title")

// Build assembles the Title for the entry with id selectedID from entries,
// which must hold that entry, its sequel/prequel chain and the chain's
// direct relations (what kitsu.Client.FetchGraph returns).
func Build(selectedID string, entries []catalogue.Entry) (Title, error) {
	g := newGraph(entries)
	sel, ok := g.byID[selectedID]
	if !ok {
		return Title{}, fmt.Errorf("%w: %s", ErrNotFound, selectedID)
	}

	switch {
	case isSeasonal(sel):
		return g.buildSeries(sel), nil
	case isMovie(sel):
		return Title{
			ID:        sel.ID,
			Name:      sel.Name,
			CoverURL:  sel.CoverURL,
			Movie:     true,
			Streaming: sel.Streaming,
			Related:   g.related([]*catalogue.Entry{sel}, nil),
		}, nil
	case sel.Subtype == catalogue.SubtypeOVA || sel.Subtype == catalogue.SubtypeSpecial:
		return Title{
			ID:       sel.ID,
			Name:     sel.Name,
			CoverURL: sel.CoverURL,
			Seasons:  []Season{season(sel)},
			Related:  g.related([]*catalogue.Entry{sel}, nil),
		}, nil
	default:
		return Title{}, fmt.Errorf("%w: %s is %s", ErrNotATitle, selectedID, sel.Subtype)
	}
}

type graph struct {
	byID map[string]*catalogue.Entry
}

func newGraph(entries []catalogue.Entry) graph {
	g := graph{byID: make(map[string]*catalogue.Entry, len(entries))}
	for i := range entries {
		g.byID[entries[i].ID] = &entries[i]
	}
	return g
}

// buildSeries assembles the Title for a selected TV or ONA entry from its
// chain: the chain's TV and ONA entries are its Seasons, everything else on
// or next to the chain is a candidate Related Title.
func (g graph) buildSeries(sel *catalogue.Entry) Title {
	chain := g.chain(sel)
	kept := dropRecuts(chain)

	var seasons []Season
	var onChain []*catalogue.Entry // non-Season entries kept on the chain
	exclude := map[string]bool{}
	for _, e := range chain {
		exclude[e.ID] = true // Seasons and recuts are never Related Titles
	}
	for _, e := range kept {
		if isSeasonal(e) {
			seasons = append(seasons, season(e))
		} else {
			onChain = append(onChain, e)
		}
	}
	if len(seasons) == 0 {
		// sel itself was the only Season and a recut, e.g. a TV recut whose
		// chain otherwise holds only the movie it recuts: keep it.
		seasons = []Season{season(sel)}
	}
	sortSeasons(seasons)

	related := g.related(chain, exclude)
	for _, e := range onChain {
		if r, ok := relatedTitle(e); ok {
			related = append(related, r)
		}
	}
	sortRelated(related)

	first := seasons[0]
	return Title{
		ID:       first.ID,
		Name:     first.Name,
		CoverURL: first.CoverURL,
		Seasons:  seasons,
		Related:  related,
	}
}

// chain is every entry reachable from sel through sequel and prequel
// relations, sel included, in the order found.
func (g graph) chain(sel *catalogue.Entry) []*catalogue.Entry {
	chain := []*catalogue.Entry{sel}
	seen := map[string]bool{sel.ID: true}
	for i := 0; i < len(chain); i++ {
		for _, r := range chain[i].Relations {
			if r.Role != catalogue.RoleSequel && r.Role != catalogue.RolePrequel {
				continue
			}
			next, ok := g.byID[r.ID]
			if !ok || seen[r.ID] {
				continue
			}
			seen[r.ID] = true
			chain = append(chain, next)
		}
	}
	return chain
}

// dropRecuts removes chain entries that are an alternative version of
// another chain entry that started earlier, such as the TV recut of the
// Mugen Train movie. When start dates are unknown nothing is dropped.
func dropRecuts(chain []*catalogue.Entry) []*catalogue.Entry {
	onChain := map[string]*catalogue.Entry{}
	for _, e := range chain {
		onChain[e.ID] = e
	}
	recut := map[string]bool{}
	for _, e := range chain {
		for _, r := range e.Relations {
			if r.Role != catalogue.RoleAlternativeVersion {
				continue
			}
			other, ok := onChain[r.ID]
			if !ok {
				continue
			}
			// Kitsu usually links both ways; mark whichever started later.
			switch {
			case earlier(other, e):
				recut[e.ID] = true
			case earlier(e, other):
				recut[other.ID] = true
			}
		}
	}
	kept := chain[:0:0]
	for _, e := range chain {
		if !recut[e.ID] {
			kept = append(kept, e)
		}
	}
	return kept
}

func earlier(a, b *catalogue.Entry) bool {
	return a.StartDate != "" && b.StartDate != "" && a.StartDate < b.StartDate
}

// related lists the Related Titles linked from the given entries by side
// story, spinoff or "other" relations, skipping ids in exclude. Recaps,
// recuts, alternative settings, character crossovers (mostly adverts),
// music videos and TV or ONA series are never Related Titles.
func (g graph) related(from []*catalogue.Entry, exclude map[string]bool) []RelatedTitle {
	seen := map[string]bool{}
	var out []RelatedTitle
	for _, e := range from {
		for _, r := range e.Relations {
			switch r.Role {
			case catalogue.RoleSideStory, catalogue.RoleSpinoff, catalogue.RoleOther:
			default:
				continue
			}
			if exclude[r.ID] || seen[r.ID] {
				continue
			}
			target, ok := g.byID[r.ID]
			if !ok {
				continue
			}
			if rt, ok := relatedTitle(target); ok {
				seen[r.ID] = true
				out = append(out, rt)
			}
		}
	}
	sortRelated(out)
	return out
}

func relatedTitle(e *catalogue.Entry) (RelatedTitle, bool) {
	switch e.Subtype {
	case catalogue.SubtypeMovie, catalogue.SubtypeSpecial, catalogue.SubtypeOVA:
	default:
		return RelatedTitle{}, false
	}
	return RelatedTitle{
		ID:        e.ID,
		Name:      e.Name,
		StartDate: e.StartDate,
		CoverURL:  e.CoverURL,
		Movie:     isMovie(e),
	}, true
}

func isSeasonal(e *catalogue.Entry) bool {
	return e.Subtype == catalogue.SubtypeTV || e.Subtype == catalogue.SubtypeONA
}

// isMovie reports whether e is watched in one go: a movie, or a special or
// OVA with a single episode.
func isMovie(e *catalogue.Entry) bool {
	switch e.Subtype {
	case catalogue.SubtypeMovie:
		return true
	case catalogue.SubtypeSpecial, catalogue.SubtypeOVA:
		return e.EpisodeCount == 1
	}
	return false
}

func season(e *catalogue.Entry) Season {
	return Season{
		ID:        e.ID,
		Name:      e.Name,
		StartDate: e.StartDate,
		CoverURL:  e.CoverURL,
		Episodes:  episodes(e),
		Streaming: e.Streaming,
	}
}

// episodes numbers a Season's Episodes 1..N, where N is the larger of the
// entry's episode count and the highest Episode Kitsu has a title or air
// date for. Kitsu also lists blank placeholders for Episodes that haven't
// aired (and for announced Seasons with no count); those beyond N are left
// out.
func episodes(e *catalogue.Entry) []Episode {
	known := map[int]catalogue.Episode{}
	n := e.EpisodeCount
	for _, ep := range e.Episodes {
		if ep.Number < 1 || (ep.Title == "" && ep.AirDate == "") {
			continue
		}
		if _, dup := known[ep.Number]; !dup {
			known[ep.Number] = ep
		}
		n = max(n, ep.Number)
	}
	if n == 0 {
		return nil
	}
	out := make([]Episode, n)
	for i := range out {
		k := known[i+1]
		out[i] = Episode{Number: i + 1, Title: k.Title, AirDate: k.AirDate}
	}
	return out
}

// byStartDate orders by start date, unknown dates last, then by id.
func byStartDate(aDate, aID, bDate, bID string) bool {
	if aDate != bDate {
		if aDate == "" || bDate == "" {
			return bDate == ""
		}
		return aDate < bDate
	}
	return aID < bID
}

func sortSeasons(s []Season) {
	sort.SliceStable(s, func(i, j int) bool {
		return byStartDate(s[i].StartDate, s[i].ID, s[j].StartDate, s[j].ID)
	})
}

func sortRelated(r []RelatedTitle) {
	sort.SliceStable(r, func(i, j int) bool {
		return byStartDate(r[i].StartDate, r[i].ID, r[j].StartDate, r[j].ID)
	})
}
