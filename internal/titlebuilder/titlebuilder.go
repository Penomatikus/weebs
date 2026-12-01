// Package titlebuilder assembles a Title from the Catalogue's separate
// per-season entries. It is a pure function over what the Kitsu adapter
// fetched and is one of weebs' two test seams.
//
// The rules are described in docs/spec.md, "Building Titles from the
// Catalogue".
package titlebuilder

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// Title is a whole anime: one or more Seasons, or a Movie, together with the
// Related Titles listed under it.
type Title struct {
	// ID is the Kitsu id the Title is known by: its first Season's, or the
	// entry's own for a Movie. Building from any Season of a Title gives the
	// same ID. A Title built with BuildFromShow has the id it was given.
	ID string
	// Name is what the Title is shown as: the secondary Catalogue's German
	// name, else the English name of the entry ID refers to, else its
	// OriginalName.
	Name string
	// OriginalName is the Kitsu name of the entry ID refers to, usually
	// romaji, e.g. "Sousou no Frieren". Search the secondary Catalogue with
	// it.
	OriginalName string
	// StartDate is when the first Season started airing, or the Movie was
	// released, as YYYY-MM-DD; empty when unknown.
	StartDate string
	// CoverURL is the cover art of the entry ID refers to; empty when Kitsu
	// has none.
	CoverURL string
	// Movie is true for a Title that has no Seasons and is watched in one go.
	Movie bool
	// Summary is a Movie's German plot summary from the secondary Catalogue;
	// empty when it has none, and for other Titles, whose Seasons carry
	// their own.
	Summary string
	// Runtime is how long a Movie runs, in minutes: the secondary
	// Catalogue's runtime, else Kitsu's. It is 0 when unknown, and for other
	// Titles.
	Runtime int
	// Streaming lists where a Movie can be watched. It is nil for other
	// Titles, whose Seasons carry their own.
	Streaming []catalogue.StreamingLink
	// StreamingByJustWatch is true when the Title's streaming services come
	// from JustWatch (through TMDB), which must then be credited. It is true
	// for Titles built with BuildFromShow; Kitsu has its own.
	StreamingByJustWatch bool
	// Seasons are ordered by start date. A Movie has none.
	Seasons []Season
	// Related are the Related Titles listed under this Title, ordered by
	// start date.
	Related []RelatedTitle
}

// Season is one Kitsu entry's run of Episodes within a Title.
type Season struct {
	// ID is the Kitsu id of the entry.
	ID string
	// Name is the English name of the entry if Kitsu has one, else its Kitsu
	// name, e.g. "Attack on Titan Season 2". A Season built with
	// BuildFromShow has TMDB's German season name, often "Staffel 2".
	Name string
	// StartDate is when the Season starts airing, as YYYY-MM-DD. Announced
	// Seasons may carry a placeholder date; it is empty when Kitsu has none.
	StartDate string
	// CoverURL is the Season's cover art; empty when Kitsu has none.
	CoverURL string
	// Summary is the Season's German plot summary: the secondary Catalogue's
	// summary of the TMDB season this Season matches, or for a Title's only
	// Season, of the whole TV show. It is empty when there is none.
	Summary string
	// EpisodeRuntime is how long an Episode usually runs, in minutes: the
	// median of the secondary Catalogue's episode runtimes, else Kitsu's
	// episode length. It is 0 when unknown.
	EpisodeRuntime int
	// Episodes are numbered 1..N without gaps. An announced Season has none.
	// A split Season's Episodes are numbered on across its parts.
	Episodes []Episode
	// Parts is how many parts a split Season has, which Kitsu lists as
	// entries of their own (e.g. Attack on Titan Season 3 and Season 3 Part
	// 2); 0 for a Season that isn't split. ID, Name, StartDate and CoverURL
	// are its first part's.
	Parts int
	// Streaming lists where the Season can be watched.
	Streaming []catalogue.StreamingLink
}

// Episode is one instalment of a Season.
type Episode struct {
	// Number counts from 1 within the Season.
	Number int
	// Title is the Episode's title; empty when the Catalogue has none, in
	// which case it is shown by number (E1, E2, ...).
	Title string
	// AirDate is when the Episode first aired, as YYYY-MM-DD; empty when
	// unknown.
	AirDate string
	// Runtime is how long the Episode runs, in minutes: the secondary
	// Catalogue's, else Kitsu's. It is 0 when unknown.
	Runtime int
	// Part is which part of a split Season the Episode belongs to, from 1;
	// 0 when the Season isn't split.
	Part int
}

// RelatedTitle points at a Movie, special or OVA connected to a Title. It is
// a Title in its own right, built with Build when someone adds it.
type RelatedTitle struct {
	// ID is the Kitsu id of the entry, to pass to Build.
	ID string
	// Name is the English name of the entry if Kitsu has one, else its Kitsu
	// name.
	Name string
	// StartDate is when it was released, as YYYY-MM-DD; empty when unknown.
	StartDate string
	// CoverURL is its cover art; empty when Kitsu has none.
	CoverURL string
	// Movie is true when it is a Movie, false when it is a Title with a
	// single Season.
	Movie bool
}

// ErrNotFound means the selected entry is not among the entries given to
// Build.
var ErrNotFound = errors.New("titlebuilder: selected entry not found")

// ErrNotATitle means the selected entry is something weebs doesn't track as
// a Title, such as a music video.
var ErrNotATitle = errors.New("titlebuilder: entry is not a Title")

// Build assembles the Title for the entry with id selectedID. entries must
// hold that entry, its sequel/prequel chain and every entry directly related
// to the chain, as kitsu.Client.FetchGraph returns them.
//
// show is TMDB's German listing of the same anime: the TV show for a Title
// with Seasons, whose seasons and episodes give German summaries, Episode
// titles and runtimes and fill gaps in Kitsu's, or the movie for a Movie,
// which gives its German summary and runtime. It names the Title in German.
// nil builds from Kitsu alone. To find it, Build without one first and search
// TMDB for the Title's OriginalName and StartDate.
//
// It returns ErrNotFound when selectedID is not among entries and
// ErrNotATitle when the entry can't be a Title.
func Build(selectedID string, entries []catalogue.Entry, show *catalogue.Show) (Title, error) {
	g := newGraph(entries)
	selected, ok := g[selectedID]
	if !ok {
		return Title{}, fmt.Errorf("%w: %s", ErrNotFound, selectedID)
	}

	switch formOf(selected) {
	case series:
		return g.buildSeries(selected, show), nil
	case movie:
		return g.buildMovie(selected, show), nil
	case singleSeason:
		return g.buildSingleSeason(selected, show), nil
	default:
		return Title{}, fmt.Errorf("%w: %s is a %s", ErrNotATitle, selectedID, selected.Subtype)
	}
}

// form is the kind of Title an entry makes when it is selected.
type form int

const (
	notATitle    form = iota
	series            // TV or ONA: one Season of a Title assembled from its chain
	movie             // a movie, or a special or OVA with a single episode
	singleSeason      // a special or OVA with several, or not yet known, episodes
)

// OnChain reports whether e, when selected, gives a Title assembled from its
// sequel/prequel chain (a TV or ONA entry). Building any other entry needs
// only the entry itself and its relations.
func OnChain(e catalogue.Entry) bool {
	return formOf(&e) == series
}

func formOf(e *catalogue.Entry) form {
	switch e.Subtype {
	case catalogue.SubtypeTV, catalogue.SubtypeONA:
		return series
	case catalogue.SubtypeMovie:
		return movie
	case catalogue.SubtypeSpecial, catalogue.SubtypeOVA:
		if e.EpisodeCount == 1 {
			return movie
		}
		return singleSeason
	default:
		return notATitle
	}
}

// graph indexes the entries Build was given by Kitsu id.
type graph map[string]*catalogue.Entry

func newGraph(entries []catalogue.Entry) graph {
	g := make(graph, len(entries))
	for i := range entries {
		g[entries[i].ID] = &entries[i]
	}
	return g
}

// buildSeries assembles a Title from the chain of a TV or ONA entry: the
// chain's TV and ONA entries are its Seasons, and the movies, specials and
// OVAs on or linked to the chain are its Related Titles.
func (g graph) buildSeries(selected *catalogue.Entry, show *catalogue.Show) Title {
	chain := g.chain(selected)

	var seasons, others []*catalogue.Entry
	for _, e := range withoutRecuts(chain) {
		if formOf(e) == series {
			seasons = append(seasons, e)
		} else {
			others = append(others, e)
		}
	}
	if len(seasons) == 0 {
		// The selected entry was the chain's only Season and is itself a
		// recut, e.g. the TV recut of a movie: keep it as the Season.
		seasons = []*catalogue.Entry{selected}
	}
	slices.SortFunc(seasons, byStartDate)

	t := newTitle(seasons[0], show)
	t.Seasons = mergeParts(newSeasons(seasons, show), seasons)
	t.Related = relatedTitles(append(others, g.linked(chain)...))
	return t
}

// buildMovie makes a Movie of the selected entry.
func (g graph) buildMovie(selected *catalogue.Entry, show *catalogue.Show) Title {
	t := newTitle(selected, show)
	t.Movie = true
	t.Runtime = selected.EpisodeLength
	if show != nil {
		t.Summary = show.Overview
		t.Runtime = cmp.Or(show.Runtime, t.Runtime)
	}
	t.Streaming = selected.Streaming
	t.Related = relatedTitles(g.linked([]*catalogue.Entry{selected}))
	return t
}

// buildSingleSeason makes a Title whose only Season is the selected entry.
func (g graph) buildSingleSeason(selected *catalogue.Entry, show *catalogue.Show) Title {
	t := newTitle(selected, show)
	t.Seasons = newSeasons([]*catalogue.Entry{selected}, show)
	t.Related = relatedTitles(g.linked([]*catalogue.Entry{selected}))
	return t
}

// newTitle starts a Title known by entry e, without Seasons or Related
// Titles.
func newTitle(e *catalogue.Entry, show *catalogue.Show) Title {
	name := shownName(e)
	if show != nil {
		name = cmp.Or(show.Name, name)
	}
	return Title{
		ID:           e.ID,
		Name:         name,
		OriginalName: e.Name,
		StartDate:    e.StartDate,
		CoverURL:     e.CoverURL,
	}
}

// shownName is how an entry is shown without the secondary Catalogue: its
// English name if Kitsu has one, else its Kitsu name.
func shownName(e *catalogue.Entry) string {
	return cmp.Or(e.EnglishName, e.Name)
}

// chain returns start and every entry reachable from it through sequel and
// prequel relations, in the order they are found.
func (g graph) chain(start *catalogue.Entry) []*catalogue.Entry {
	chain := []*catalogue.Entry{start}
	onChain := map[string]bool{start.ID: true}
	for i := 0; i < len(chain); i++ {
		for _, r := range chain[i].Relations {
			if r.Role != catalogue.RoleSequel && r.Role != catalogue.RolePrequel {
				continue
			}
			next, ok := g[r.ID]
			if !ok || onChain[r.ID] {
				continue
			}
			onChain[r.ID] = true
			chain = append(chain, next)
		}
	}
	return chain
}

// linkRoles are the relations through which an entry can become a Related
// Title. Recaps (summary), alternative versions and settings, and character
// crossovers (mostly adverts) are never followed.
var linkRoles = map[catalogue.Role]bool{
	catalogue.RoleSideStory: true,
	catalogue.RoleSpinoff:   true,
	catalogue.RoleOther:     true,
}

// linked returns the entries that from links to through linkRoles, other
// than from's own entries. It may return an entry more than once.
func (g graph) linked(from []*catalogue.Entry) []*catalogue.Entry {
	own := map[string]bool{}
	for _, e := range from {
		own[e.ID] = true
	}
	var out []*catalogue.Entry
	for _, e := range from {
		for _, r := range e.Relations {
			target, ok := g[r.ID]
			if ok && linkRoles[r.Role] && !own[r.ID] {
				out = append(out, target)
			}
		}
	}
	return out
}

// withoutRecuts drops the chain entries that are an alternative version of
// another chain entry that started earlier, such as the TV recut of the
// Mugen Train movie.
func withoutRecuts(chain []*catalogue.Entry) []*catalogue.Entry {
	onChain := map[string]*catalogue.Entry{}
	for _, e := range chain {
		onChain[e.ID] = e
	}
	// Kitsu usually links alternative versions both ways, but not always.
	alternatives := map[string][]*catalogue.Entry{}
	for _, e := range chain {
		for _, r := range e.Relations {
			if other, ok := onChain[r.ID]; ok && r.Role == catalogue.RoleAlternativeVersion {
				alternatives[e.ID] = append(alternatives[e.ID], other)
				alternatives[other.ID] = append(alternatives[other.ID], e)
			}
		}
	}

	isRecut := func(e *catalogue.Entry) bool {
		return slices.ContainsFunc(alternatives[e.ID], func(original *catalogue.Entry) bool {
			return startedBefore(original, e)
		})
	}
	return slices.DeleteFunc(slices.Clone(chain), isRecut)
}

// startedBefore reports whether a started before b. It is false when either
// start date is unknown.
func startedBefore(a, b *catalogue.Entry) bool {
	return a.StartDate != "" && b.StartDate != "" && a.StartDate < b.StartDate
}

// relatedTitles turns the movies, specials and OVAs among candidates into
// Related Titles, once each and ordered by start date. Everything else, such
// as music videos and TV or ONA series off the chain, is left out.
func relatedTitles(candidates []*catalogue.Entry) []RelatedTitle {
	seen := map[string]bool{}
	var keep []*catalogue.Entry
	for _, e := range candidates {
		f := formOf(e)
		if (f == movie || f == singleSeason) && !seen[e.ID] {
			seen[e.ID] = true
			keep = append(keep, e)
		}
	}
	slices.SortFunc(keep, byStartDate)
	return mapEntries(keep, newRelatedTitle)
}

func newRelatedTitle(e *catalogue.Entry) RelatedTitle {
	return RelatedTitle{
		ID:        e.ID,
		Name:      shownName(e),
		StartDate: e.StartDate,
		CoverURL:  e.CoverURL,
		Movie:     formOf(e) == movie,
	}
}

// newSeasons makes Seasons of entries, which must be ordered by start date,
// summarising them and filling gaps in their Episodes from show when it is
// not nil.
func newSeasons(entries []*catalogue.Entry, show *catalogue.Show) []Season {
	blocks := showBlocks(entries, show)
	seasons := make([]Season, len(entries))
	for i, e := range entries {
		seasons[i] = Season{
			ID:             e.ID,
			Name:           shownName(e),
			StartDate:      e.StartDate,
			CoverURL:       e.CoverURL,
			Summary:        summaryOf(e, blocks[i], show, len(entries) == 1),
			EpisodeRuntime: cmp.Or(medianRuntime(blocks[i]), e.EpisodeLength),
			Episodes:       episodesOf(e, blocks[i]),
			Streaming:      e.Streaming,
		}
	}
	return seasons
}

// summaryOf returns the German summary of Season e, whose episodes in show
// are block: that of the TMDB season it matches, or, for a Title's only
// Season, of the whole show. It is "" when show is nil or has none.
func summaryOf(e *catalogue.Entry, block []catalogue.ShowEpisode, show *catalogue.Show, onlySeason bool) string {
	if show == nil {
		return ""
	}
	var own string
	if s, ok := showSeasonOf(block, e.EpisodeCount, show); ok && !copiedOverview(s, show) {
		own = s.Overview
	}
	if onlySeason {
		return cmp.Or(own, show.Overview)
	}
	return own
}

// copiedOverview reports whether TMDB gives season s the same summary as an
// earlier season of show. Its German summaries are sometimes copied from the
// season before (Demon Slayer's Hashira Training, One Piece's season 17), so
// the copy describes the wrong season; the earlier season keeps its own.
func copiedOverview(s catalogue.ShowSeason, show *catalogue.Show) bool {
	return slices.ContainsFunc(show.Seasons, func(other catalogue.ShowSeason) bool {
		return other.Number < s.Number && other.Overview == s.Overview
	})
}

// medianRuntime returns the median runtime of the episodes in block that have
// one, the lower of the two middle ones for an even count, so a few
// double-length episodes don't change it; 0 when none has one.
func medianRuntime(block []catalogue.ShowEpisode) int {
	var runtimes []int
	for _, ep := range block {
		if ep.Runtime > 0 {
			runtimes = append(runtimes, ep.Runtime)
		}
	}
	if len(runtimes) == 0 {
		return 0
	}
	slices.Sort(runtimes)
	return runtimes[(len(runtimes)-1)/2]
}

// episodesOf numbers an entry's Episodes 1..N, where N is the larger of its
// episode count and the last Episode Kitsu has a title or air date for.
// Placeholders past N are left out. Episode n is titled from tmdb[n-1] (in
// German) when it has a title, else from Kitsu (usually English); it takes
// its runtime from tmdb[n-1] too, else Kitsu's length, and only the air date
// Kitsu lacks. When Kitsu doesn't know the episode count, N also covers all
// of tmdb, for long runners Kitsu lags behind on.
func episodesOf(e *catalogue.Entry, tmdb []catalogue.ShowEpisode) []Episode {
	known := map[int]catalogue.Episode{}
	last := e.EpisodeCount
	for _, ep := range e.Episodes {
		if !ep.Placeholder() {
			known[ep.Number] = ep
			last = max(last, ep.Number)
		}
	}
	if e.EpisodeCount == 0 {
		last = max(last, len(tmdb))
	}
	if last == 0 {
		return nil
	}

	episodes := make([]Episode, last)
	for i := range episodes {
		n := i + 1
		ep := Episode{Number: n, Title: known[n].Title, AirDate: known[n].AirDate, Runtime: known[n].Length}
		if i < len(tmdb) {
			ep.Title = cmp.Or(tmdb[i].Title, ep.Title)
			ep.AirDate = cmp.Or(ep.AirDate, tmdb[i].AirDate)
			ep.Runtime = cmp.Or(tmdb[i].Runtime, ep.Runtime)
		}
		episodes[i] = ep
	}
	return episodes
}

// byStartDate orders entries by start date, unknown dates last, then by id.
func byStartDate(a, b *catalogue.Entry) int {
	switch {
	case a.StartDate == b.StartDate:
		return cmp.Compare(a.ID, b.ID)
	case a.StartDate == "":
		return 1
	case b.StartDate == "":
		return -1
	default:
		return cmp.Compare(a.StartDate, b.StartDate)
	}
}

// mapEntries applies f to each entry; it returns nil for no entries.
func mapEntries[T any](entries []*catalogue.Entry, f func(*catalogue.Entry) T) []T {
	if len(entries) == 0 {
		return nil
	}
	out := make([]T, len(entries))
	for i, e := range entries {
		out[i] = f(e)
	}
	return out
}
