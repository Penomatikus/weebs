package titlebuilder

import (
	"cmp"
	"fmt"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// BuildFromShow builds the Title of an anime the primary Catalogue doesn't
// list from its secondary Catalogue listing alone, known as id: a Movie for a
// movie, otherwise a Title whose Seasons are TMDB's own seasons. It has no
// Related Titles. Its streaming services come from JustWatch through TMDB and
// are listed for the Movie, or for every Season, as TMDB has them only for
// the whole show. A show found by search, without its seasons, gives a Title
// without Seasons.
func BuildFromShow(id string, show catalogue.Show) Title {
	t := Title{
		ID:                   id,
		Name:                 cmp.Or(show.Name, show.OriginalName),
		OriginalName:         show.OriginalName,
		StartDate:            show.FirstAirDate,
		CoverURL:             show.CoverURL,
		StreamingByJustWatch: true,
	}
	if show.Movie {
		t.Movie = true
		t.Summary = show.Overview
		t.Runtime = show.Runtime
		t.Streaming = show.Streaming
		return t
	}
	for _, s := range show.Seasons {
		t.Seasons = append(t.Seasons, seasonFromShow(id, s, &show))
	}
	return t
}

// seasonFromShow makes a Season of TMDB season s of show, for the Title known
// as titleID. Its Episodes are numbered from 1 in TMDB's order, as some shows
// number all their episodes in one run.
func seasonFromShow(titleID string, s catalogue.ShowSeason, show *catalogue.Show) Season {
	season := Season{
		ID:             fmt.Sprintf("%s-%d", titleID, s.Number),
		Name:           cmp.Or(s.Name, fmt.Sprintf("Staffel %d", s.Number)),
		StartDate:      cmp.Or(s.AirDate, firstShowAirDate(s)),
		CoverURL:       cmp.Or(s.CoverURL, show.CoverURL),
		EpisodeRuntime: medianRuntime(s.Episodes),
		Streaming:      show.Streaming,
	}
	if !copiedOverview(s, show) {
		season.Summary = s.Overview
	}
	if len(show.Seasons) == 1 {
		season.Summary = cmp.Or(season.Summary, show.Overview)
	}
	for i, ep := range s.Episodes {
		season.Episodes = append(season.Episodes, Episode{Number: i + 1, Title: ep.Title, AirDate: ep.AirDate, Runtime: ep.Runtime})
	}
	return season
}

// firstShowAirDate returns when s's first episode aired, or "" when unknown.
func firstShowAirDate(s catalogue.ShowSeason) string {
	if len(s.Episodes) == 0 {
		return ""
	}
	return s.Episodes[0].AirDate
}
