package titlebuilder_test

import (
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

func TestBuildFromShow(t *testing.T) {
	show := catalogtest.Show(t, "bass-x-machina")

	title := titlebuilder.BuildFromShow("tmdb-tv-314271", *show)

	if title.ID != "tmdb-tv-314271" || title.Name != "Bass X Machina" || title.Movie || !title.StreamingByJustWatch {
		t.Fatalf("title = %q (%s), Movie %v, JustWatch %v", title.Name, title.ID, title.Movie, title.StreamingByJustWatch)
	}
	if len(title.Seasons) != 1 {
		t.Fatalf("got %d Seasons, want TMDB's 1", len(title.Seasons))
	}
	s := title.Seasons[0]
	if s.Name != "Staffel 1" || s.StartDate != "2026-11-03" || len(s.Episodes) != 6 || s.CoverURL == "" {
		t.Errorf("Season = %q from %s, %d Episodes, cover %q", s.Name, s.StartDate, len(s.Episodes), s.CoverURL)
	}
	if ep := s.Episodes[0]; ep.Number != 1 || ep.Title != "Bis dahin ... bin ich Bass Reeves" || ep.Runtime != 41 {
		t.Errorf("E1 = %+v", ep)
	}
	// TMDB has no summary for the season, so the only Season gets the show's.
	if s.Summary == "" || s.Summary != show.Overview {
		t.Errorf("summary = %.60q, want the show's", s.Summary)
	}
	if len(s.Streaming) != 1 || s.Streaming[0].Site != "Netflix" {
		t.Errorf("streaming = %+v, want the show's Netflix", s.Streaming)
	}
}

func TestBuildFromShowMovie(t *testing.T) {
	movie := catalogtest.Movie(t, "mugen-train")

	title := titlebuilder.BuildFromShow("tmdb-movie-635302", *movie)

	if !title.Movie || title.Runtime != 117 || title.Summary != movie.Overview || title.Seasons != nil || len(title.Streaming) == 0 {
		t.Errorf("movie = %q, %d minutes, %d Seasons, streaming %v", title.Name, title.Runtime, len(title.Seasons), title.Streaming)
	}
}
