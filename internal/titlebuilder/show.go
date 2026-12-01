package titlebuilder

import "github.com/Penomatikus/weebs/internal/catalogue"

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
	anchors := anchorsOf(seasons, show.Episodes)
	for i, start := range anchors {
		if start >= 0 {
			blocks[i] = show.Episodes[start:nextAnchor(anchors[i+1:], len(show.Episodes))]
		}
	}
	return blocks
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
