package titlebuilder_test

import (
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
)

// overviewOf returns TMDB's summary of season n of show.
func overviewOf(t *testing.T, show *catalogue.Show, n int) string {
	t.Helper()
	for _, s := range show.Seasons {
		if s.Number == n {
			if s.Overview == "" {
				t.Fatalf("the fixture has no summary for TMDB season %d", n)
			}
			return s.Overview
		}
	}
	t.Fatalf("the fixture has no TMDB season %d", n)
	return ""
}

func TestBuildSummarisesSeasonsFromMatchingTMDBSeasons(t *testing.T) {
	frierenShow := catalogtest.Show(t, "frieren")
	aotShow := catalogtest.Show(t, "attack-on-titan")
	demonSlayerShow := catalogtest.Show(t, "demon-slayer")
	frieren := buildWith(t, "46474", catalogtest.Entries(t, "frieren"), frierenShow)
	aot := buildWith(t, "7442", catalogtest.Entries(t, "attack-on-titan"), aotShow)
	demonSlayer := buildWith(t, "41370", catalogtest.Entries(t, "demon-slayer"), demonSlayerShow)

	tests := []struct {
		name string
		got  string
		want string
	}{
		// TMDB's season 1 holds both of Frieren's Seasons: the first starts
		// it, the second starts partway in.
		{"Frieren S1 starts TMDB S1", frieren.Seasons[0].Summary, overviewOf(t, frierenShow, 1)},
		{"Frieren S2 starts partway into TMDB S1", frieren.Seasons[1].Summary, ""},
		{"Frieren S3 is only announced", frieren.Seasons[2].Summary, ""},
		// Seasons 3 and Final Season are each two parts; their first parts
		// start TMDB S3 and S4.
		{"AoT Season 3 starts TMDB S3", aot.Seasons[2].Summary, overviewOf(t, aotShow, 3)},
		{"AoT Final Season starts TMDB S4", aot.Seasons[3].Summary, overviewOf(t, aotShow, 4)},
		// TMDB files the dropped TV recut of Mugen Train as its season 2,
		// right after Season 1's episodes; Season 1 still matches S1.
		{"Demon Slayer S1 before the recut", demonSlayer.Seasons[0].Summary, overviewOf(t, demonSlayerShow, 1)},
		{"Demon Slayer Swordsmith Village", demonSlayer.Seasons[2].Summary, overviewOf(t, demonSlayerShow, 4)},
		// TMDB's German summary of Hashira Training is a copy of Swordsmith
		// Village's.
		{"Demon Slayer Hashira Training has a copied summary", demonSlayer.Seasons[3].Summary, ""},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: summary = %.60q, want %.60q", tt.name, tt.got, tt.want)
		}
	}
}

func TestBuildSummarisesAnOnlySeasonFromTheShow(t *testing.T) {
	show := catalogtest.Show(t, "one-piece")

	// One Piece's single Season spans all 23 TMDB seasons, so it matches
	// none of them.
	onePiece := buildWith(t, "12", catalogtest.Entries(t, "one-piece"), show)

	if got := onePiece.Seasons[0].Summary; got == "" || got != show.Overview {
		t.Errorf("summary = %.60q, want the show's %.60q", got, show.Overview)
	}
}

func TestBuildWithoutShowHasNoSummaries(t *testing.T) {
	frieren := buildWith(t, "46474", catalogtest.Entries(t, "frieren"), nil)

	for _, s := range frieren.Seasons {
		if s.Summary != "" {
			t.Errorf("%s: summary = %.60q, want none without TMDB (Kitsu's are English)", s.Name, s.Summary)
		}
	}
}

func TestBuildEpisodeRuntimes(t *testing.T) {
	entries := catalogtest.Entries(t, "frieren")
	withShow := build(t, "frieren", "46474", entries)
	kitsuOnly := buildWith(t, "46474", entries, nil)

	tests := []struct {
		name      string
		got, want int
	}{
		{"TMDB's median episode runtime", withShow.Seasons[0].EpisodeRuntime, 25},
		{"Kitsu's episode length without TMDB", kitsuOnly.Seasons[0].EpisodeRuntime, 24},
		{"unknown for an announced Season", withShow.Seasons[2].EpisodeRuntime, 0},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: %d minutes, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestBuildMovieSummaryAndRuntime(t *testing.T) {
	entries := catalogtest.Entries(t, "demon-slayer")
	mugen := catalogtest.Movie(t, "mugen-train")

	withMovie := buildWith(t, "42586", entries, mugen)
	if withMovie.Summary != mugen.Overview || withMovie.Summary == "" || withMovie.Runtime != 117 {
		t.Errorf("Mugen Train = %.60q, %d minutes; want TMDB's summary and 117", withMovie.Summary, withMovie.Runtime)
	}

	kitsuOnly := buildWith(t, "42586", entries, nil)
	if kitsuOnly.Summary != "" || kitsuOnly.Runtime != 117 {
		t.Errorf("Mugen Train without TMDB = %.60q, %d minutes; want no summary and Kitsu's 117", kitsuOnly.Summary, kitsuOnly.Runtime)
	}

	// The runtime falls back to Kitsu's when TMDB doesn't know it.
	mugen.Runtime = 0
	if got := buildWith(t, "42586", entries, mugen).Runtime; got != 117 {
		t.Errorf("Mugen Train with TMDB lacking a runtime: %d minutes, want Kitsu's 117", got)
	}
}
