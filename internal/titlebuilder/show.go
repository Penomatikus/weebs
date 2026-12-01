package titlebuilder

import (
	"slices"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// TMDB splits a show into seasons its own way: Frieren's two Seasons are one
// TMDB season, Attack on Titan's Final Season Parts 1 and 2 are one, and
// Demon Slayer's TMDB seasons include the TV recut weebs drops. So Seasons
// are mapped onto TMDB's episodes by air date, not by season number.

// showBlocks splits show's episodes among seasons, which must be ordered by
// start date, and returns each Season's block, in the same order. A Season's
// block starts at its anchor, the first episode that aired within a day of
// the Season's start, and runs up to the next Season's anchor or to the end
// of the show. A Season TMDB has no anchor for, such as an announced one,
// gets no block; so do all Seasons when show is nil.
func showBlocks(seasons []*catalogue.Entry, show *catalogue.Show) [][]catalogue.ShowEpisode {
	blocks := make([][]catalogue.ShowEpisode, len(seasons))
	if show == nil {
		return blocks
	}
	eps := show.Episodes()
	anchors := anchorsOf(seasons, eps)
	for i, start := range anchors {
		if start >= 0 {
			blocks[i] = eps[start:nextAnchor(anchors[i+1:], len(eps))]
		}
	}
	return blocks
}

// showSeasonOf returns the TMDB season that a Season of episodeCount
// Episodes (0 when unknown) matches, given its block in show: the Season's
// own episodes, the first episodeCount of block, start at the season's first
// episode and lie within it. Only the Season's own episodes count because a
// block also runs over TMDB episodes weebs leaves out, such as Demon Slayer's
// TV recut that TMDB files as a season of its own. A Season that TMDB merged
// with another into one TMDB season can still match when it comes first; one
// that spans several TMDB seasons or starts partway into one, such as
// Frieren's second, matches none.
func showSeasonOf(block []catalogue.ShowEpisode, episodeCount int, show *catalogue.Show) (catalogue.ShowSeason, bool) {
	if len(block) == 0 {
		return catalogue.ShowSeason{}, false
	}
	if episodeCount > 0 && episodeCount < len(block) {
		block = block[:episodeCount]
	}
	for _, s := range show.Seasons {
		if s.Number != block[0].Season {
			continue
		}
		startsIt := len(s.Episodes) > 0 && s.Episodes[0].Number == block[0].Number
		within := !slices.ContainsFunc(block, func(ep catalogue.ShowEpisode) bool { return ep.Season != s.Number })
		return s, startsIt && within
	}
	return catalogue.ShowSeason{}, false
}

// anchorsOf returns, for each Season, the index in eps of its anchor, or -1
// when it has none.
func anchorsOf(seasons []*catalogue.Entry, eps []catalogue.ShowEpisode) []int {
	anchors := make([]int, len(seasons))
	for i, s := range seasons {
		anchors[i] = anchorOf(s, eps)
	}
	return anchors
}

// anchorOf returns the index of the first episode in eps that aired within a
// day of season's start date or of its first Episode's air date, or -1 when
// there is none. Kitsu's start date and first air date sometimes disagree by
// a day, so both are tried.
func anchorOf(season *catalogue.Entry, eps []catalogue.ShowEpisode) int {
	starts := []string{season.StartDate, firstAirDate(season)}
	for i := range eps {
		for _, start := range starts {
			if catalogue.WithinADay(eps[i].AirDate, start) {
				return i
			}
		}
	}
	return -1
}

// firstAirDate returns when Episode 1 of e aired, or "" when Kitsu doesn't
// know.
func firstAirDate(e *catalogue.Entry) string {
	for _, ep := range e.Episodes {
		if ep.Number == 1 {
			return ep.AirDate
		}
	}
	return ""
}

// nextAnchor returns the first anchor in later that a Season has, or end
// when none does.
func nextAnchor(later []int, end int) int {
	for _, a := range later {
		if a >= 0 {
			return a
		}
	}
	return end
}
