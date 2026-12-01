package titlebuilder_test

import (
	"reflect"
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

// withoutTitles clears every Episode title in show, as if TMDB had none.
func withoutTitles(show *catalogue.Show) *catalogue.Show {
	for _, season := range show.Seasons {
		for i := range season.Episodes {
			season.Episodes[i].Title = ""
		}
	}
	return show
}

func build(t *testing.T, fixture, selected string, entries []catalogue.Entry) titlebuilder.Title {
	t.Helper()
	return buildWith(t, selected, entries, catalogtest.Show(t, fixture))
}

func buildWith(t *testing.T, selected string, entries []catalogue.Entry, show *catalogue.Show) titlebuilder.Title {
	t.Helper()
	title, err := titlebuilder.Build(selected, entries, show)
	if err != nil {
		t.Fatal(err)
	}
	return title
}

func TestBuildMapsSeasonsOntoShow(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		selected string
		season   int // index into Title.Seasons
		want     titlebuilder.Episode
	}{
		// TMDB's German titles win over Kitsu's, so they show which TMDB
		// episode each Episode was mapped to.
		{"Frieren Season 2 continues TMDB's season 1 at E29", "frieren", "46474", 1,
			titlebuilder.Episode{Number: 1, Title: "Lasst uns aufbrechen", AirDate: "2026-01-16", Runtime: 23}},
		{"Frieren Season 2 ends with TMDB's last episode", "frieren", "46474", 1,
			titlebuilder.Episode{Number: 10, Title: "Ein herrlicher Anblick", AirDate: "2026-03-27", Runtime: 23}},
		{"Frieren Season 1 ends before Season 2's anchor", "frieren", "46474", 0,
			titlebuilder.Episode{Number: 28, Title: "Weil es peinlich wäre, wenn man sich wiedersähe", AirDate: "2024-03-22", Runtime: 24}},
		// AoT's Season 3 Part 2 starts mid TMDB season; it is part 2 of
		// Season 3, so its E1 is Season 3's E13.
		{"split Season's part starts mid TMDB season", "attack-on-titan", "7442", 2,
			titlebuilder.Episode{Number: 13, Title: "Die Stadt, in der alles begann", AirDate: "2019-04-29", Runtime: 24, Part: 2}},
		{"Kitsu dates a Season a day earlier than TMDB", "attack-on-titan", "7442", 3,
			titlebuilder.Episode{Number: 17, Title: "Verurteilung", AirDate: "2022-01-09", Runtime: 24, Part: 2}},
		{"the dropped recut's TMDB season is skipped", "demon-slayer", "41370", 1,
			titlebuilder.Episode{Number: 1, Title: "Säule des Klangs: Uzui Tengen", AirDate: "2021-12-05", Runtime: 47}},
		{"Dandadan Season 2 is TMDB's season 1 from E13", "dandadan", "48269", 1,
			titlebuilder.Episode{Number: 1, Title: "Das ist also die Legende von der Riesenschlange", AirDate: "2025-07-03", Runtime: 24}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title := build(t, tt.fixture, tt.selected, catalogtest.Entries(t, tt.fixture))
			if got := title.Seasons[tt.season].Episodes[tt.want.Number-1]; got != tt.want {
				t.Errorf("Season %d E%d = %+v, want %+v", tt.season+1, tt.want.Number, got, tt.want)
			}
		})
	}
}

func TestBuildWithShowKeepsKitsuEpisodeCounts(t *testing.T) {
	for _, tc := range []struct{ fixture, selected string }{
		{"frieren", "46474"},        // announced Season 3 stays empty
		{"attack-on-titan", "7442"}, // TMDB merges Final Season Parts 1 and 2
		{"demon-slayer", "41370"},   // Season 1's block runs into the recut's
		{"dandadan", "48269"},       // announced Season 3 stays empty
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			entries := catalogtest.Entries(t, tc.fixture)
			kitsuOnly, err := titlebuilder.Build(tc.selected, entries, nil)
			if err != nil {
				t.Fatal(err)
			}
			withShow := build(t, tc.fixture, tc.selected, entries)
			got, want := shapeOf(withShow), shapeOf(kitsuOnly)
			got.Name, want.Name = "", "" // only the show has the German name
			if !reflect.DeepEqual(got, want) {
				t.Errorf("with show\n got %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestBuildFillsGapsFromShow(t *testing.T) {
	aot := build(t, "attack-on-titan", "7442", catalogtest.Entries(t, "attack-on-titan"))
	want := titlebuilder.Episode{Number: 22, Title: "Die andere Seite der Mauer", AirDate: "2019-07-01", Runtime: 24, Part: 2}
	if got := aot.Seasons[2].Episodes[21]; got != want {
		t.Errorf("AoT Season 3 E22 (Part 2 E10) = %+v, want %+v (Kitsu has no air date)", got, want)
	}

	// While a Season airs, Kitsu may not know its episode count yet. Its
	// Episodes then run up to where TMDB's next Season starts.
	frieren := catalogtest.Entries(t, "frieren")
	frieren[0].EpisodeCount = 0
	if n := len(build(t, "frieren", "46474", frieren).Seasons[0].Episodes); n != 28 {
		t.Errorf("Frieren Season 1 with no Kitsu count has %d Episodes, want 28", n)
	}

	onePiece := build(t, "one-piece", "12", catalogtest.Entries(t, "one-piece"))
	eps := onePiece.Seasons[0].Episodes
	if n := len(eps); n != 1180 {
		t.Fatalf("One Piece has %d Episodes, want 1180: Kitsu doesn't know the count, so TMDB's newer episodes are added", n)
	}
	want = titlebuilder.Episode{Number: 1180, Title: "Elbaph in Verzweiflung. Teuflischer Pakt, „Domi Reversi“", AirDate: "2026-09-27", Runtime: 24}
	if got := eps[1179]; got != want {
		t.Errorf("One Piece E1180 = %+v, want %+v", got, want)
	}
	for _, ep := range eps {
		if ep.Title == "" || ep.AirDate == "" {
			t.Fatalf("One Piece E%d still has a gap: %+v", ep.Number, ep)
		}
	}
}

func TestBuildFallsBackToKitsuTitles(t *testing.T) {
	frieren := buildWith(t, "46474", catalogtest.Entries(t, "frieren"), withoutTitles(catalogtest.Show(t, "frieren")))

	want := titlebuilder.Episode{Number: 1, Title: "Shall We Go, Then?", AirDate: "2026-01-16", Runtime: 23}
	if got := frieren.Seasons[1].Episodes[0]; got != want {
		t.Errorf("Season 2 E1 without TMDB titles = %+v, want Kitsu's %+v", got, want)
	}
}

func TestBuildNames(t *testing.T) {
	noGermanName := catalogtest.Show(t, "frieren")
	noGermanName.Name = ""

	tests := []struct {
		name               string
		title              titlebuilder.Title
		wantName, wantOrig string
		wantStart          string
	}{
		{"German name from TMDB",
			buildWith(t, "49240", catalogtest.Entries(t, "frieren"), catalogtest.Show(t, "frieren")),
			"Frieren - Nach dem Ende der Reise", "Sousou no Frieren", "2023-09-29"},
		{"English name when TMDB has no German one",
			buildWith(t, "46474", catalogtest.Entries(t, "frieren"), noGermanName),
			"Frieren: Beyond Journey’s End", "Sousou no Frieren", "2023-09-29"},
		{"English name without TMDB",
			buildWith(t, "41370", catalogtest.Entries(t, "demon-slayer"), nil),
			"Demon Slayer: Kimetsu no Yaiba", "Kimetsu no Yaiba", "2019-04-06"},
		{"German name of a Movie",
			buildWith(t, "42586", catalogtest.Entries(t, "demon-slayer"), catalogtest.Movie(t, "mugen-train")),
			"Demon Slayer: Kimetsu no Yaiba - Mugen Train", "Kimetsu no Yaiba: Mugen Ressha-hen", "2020-10-16"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.title.Name != tt.wantName || tt.title.OriginalName != tt.wantOrig || tt.title.StartDate != tt.wantStart {
				t.Errorf("Title = %q (original %q, from %s), want %q (original %q, from %s)",
					tt.title.Name, tt.title.OriginalName, tt.title.StartDate, tt.wantName, tt.wantOrig, tt.wantStart)
			}
		})
	}

	ds := buildWith(t, "41370", catalogtest.Entries(t, "demon-slayer"), nil)
	if got := ds.Seasons[1].Name; got != "Demon Slayer: Kimetsu no Yaiba - Entertainment District Arc" {
		t.Errorf("Season 2 name = %q, want Kitsu's English name", got)
	}
}
