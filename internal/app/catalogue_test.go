package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/clock"
)

// newCatalogueApp returns an App on the recorded Catalogue fixtures. Search
// and Title don't touch weebs' database, so it has none.
func newCatalogueApp() (*app.App, *catalogtest.Kitsu, *catalogtest.TMDB) {
	kitsu, tmdb := catalogtest.NewKitsu(), catalogtest.NewTMDB()
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return app.New(app.Deps{Clock: clk, Primary: kitsu, Secondary: tmdb}), kitsu, tmdb
}

func search(t *testing.T, a *app.App, query string) []app.SearchResult {
	t.Helper()
	found, err := a.Search(context.Background(), query)
	if err != nil {
		t.Fatalf("Search(%q): %v", query, err)
	}
	return found.Results
}

// byID returns the results with the given id.
func byID(results []app.SearchResult, id string) []app.SearchResult {
	var out []app.SearchResult
	for _, r := range results {
		if r.ID == id {
			out = append(out, r)
		}
	}
	return out
}

func TestSearchMergesSeasonsIntoTheirTitle(t *testing.T) {
	a, _, _ := newCatalogueApp()

	results := search(t, a, "dandadan")

	if len(results) != 1 {
		t.Fatalf("got %d results, want Dandadan's three Season hits as one: %+v", len(results), results)
	}
	got := results[0]
	if got.ID != "48269" || got.Name != "DAN DA DAN" || got.OriginalName != "Dandadan" || got.Seasons != 3 || got.StartDate != "2024-10-03" || got.Movie || got.CoverURL == "" {
		t.Errorf("result = %+v", got)
	}
}

func TestSearchKeepsMoviesAndSpinoffsSeparate(t *testing.T) {
	a, _, _ := newCatalogueApp()

	results := search(t, a, "attack on titan")

	// Six Kitsu Seasons, two of them second parts.
	if aot := byID(results, "7442"); len(aot) != 1 || aot[0].Seasons != 4 {
		t.Errorf("Attack on Titan results = %+v, want one with 4 Seasons", aot)
	}
	for _, season := range []string{"8671", "13569", "41982", "42422", "44240"} {
		if len(byID(results, season)) != 0 {
			t.Errorf("Season %s is a result of its own", season)
		}
	}
	if jh := byID(results, "11315"); len(jh) != 1 {
		t.Errorf("Junior High (an off-chain TV series) results = %+v, want its own", jh)
	}
	if fc := byID(results, "46038"); len(fc) != 1 || !fc[0].Movie {
		t.Errorf("Final Chapters Part 1 results = %+v, want a Movie of its own", fc)
	}
	if mv := byID(results, "46301"); len(mv) != 0 {
		t.Errorf("music video is a result: %+v", mv)
	}
}

func TestSearchFindsTitleFromALaterSeasonOrRecut(t *testing.T) {
	a, _, _ := newCatalogueApp()

	results := search(t, a, "kimetsu no yaiba")

	if ds := byID(results, "41370"); len(ds) != 1 || ds[0].Seasons != 4 {
		t.Errorf("Demon Slayer results = %+v, want one with 4 Seasons", ds)
	}
	if recut := byID(results, "45249"); len(recut) != 0 {
		t.Errorf("the dropped TV recut is a result: %+v", recut)
	}
	if movie := byID(results, "42586"); len(movie) != 1 || !movie[0].Movie || movie[0].StartDate != "2020-10-16" {
		t.Errorf("Mugen Train results = %+v, want a Movie released 2020-10-16", movie)
	}
}

func TestSearchNamesTitlesInGerman(t *testing.T) {
	a, _, _ := newCatalogueApp()

	frieren := byID(search(t, a, "frieren"), "46474")
	if len(frieren) != 1 || frieren[0].Name != "Frieren - Nach dem Ende der Reise" || frieren[0].OriginalName != "Sousou no Frieren" {
		t.Errorf("Frieren results = %+v, want TMDB's German name", frieren)
	}
	movie := byID(search(t, a, "kimetsu no yaiba"), "42586")
	if len(movie) != 1 || movie[0].Name != "Demon Slayer: Kimetsu no Yaiba - Mugen Train" {
		t.Errorf("Mugen Train results = %+v, want TMDB's German movie name", movie)
	}
}

func TestSearchWithoutSecondaryCatalogueUsesEnglishNames(t *testing.T) {
	a, _, tmdb := newCatalogueApp()
	tmdb.Down = true

	frieren := byID(search(t, a, "frieren"), "46474")
	if len(frieren) != 1 || frieren[0].Name != "Frieren: Beyond Journey’s End" {
		t.Errorf("Frieren results = %+v, want Kitsu's English name", frieren)
	}
}

func TestSearchWithBlankQueryDoesNotAskTheCatalogue(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()
	kitsu.Down = true

	if results := search(t, a, "   "); results != nil {
		t.Errorf("results = %+v, want none", results)
	}
}

func TestSearchFailsWhenCatalogueIsDown(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()
	kitsu.Down = true

	if _, err := a.Search(context.Background(), "dandadan"); !errors.Is(err, app.ErrCatalogueUnavailable) {
		t.Errorf("err = %v, want ErrCatalogueUnavailable", err)
	}
}

func title(t *testing.T, a *app.App, id string) app.Title {
	t.Helper()
	got, err := a.Title(context.Background(), id)
	if err != nil {
		t.Fatalf("Title(%s): %v", id, err)
	}
	return got
}

func TestTitleFromAnySeason(t *testing.T) {
	a, _, _ := newCatalogueApp()

	got := title(t, a, "49240") // Frieren Season 2

	if got.ID != "46474" || len(got.Seasons) != 3 {
		t.Fatalf("Title = %s with %d Seasons, want 46474 with 3", got.ID, len(got.Seasons))
	}
	if got.Name != "Frieren - Nach dem Ende der Reise" || got.OriginalName != "Sousou no Frieren" {
		t.Errorf("Title is named %q (original %q), want TMDB's German name", got.Name, got.OriginalName)
	}
	want := app.Episode{Number: 1, Title: "Lasst uns aufbrechen", AirDate: "2026-01-16", Runtime: 23}
	if ep := got.Seasons[1].Episodes[0]; ep != want {
		t.Errorf("Season 2 E1 = %+v, want %+v", ep, want)
	}
}

func TestTitleFillsGapsFromSecondaryCatalogue(t *testing.T) {
	a, _, _ := newCatalogueApp()

	got := title(t, a, "12")

	eps := got.Seasons[0].Episodes
	if len(eps) != 1180 || eps[1179].Title == "" {
		t.Fatalf("One Piece has %d Episodes, want TMDB's 1180 with titles", len(eps))
	}
}

func TestTitleWithoutSecondaryCatalogueUsesPrimaryAlone(t *testing.T) {
	down, _, tmdb := newCatalogueApp()
	tmdb.Down = true
	none := app.New(app.Deps{Primary: catalogtest.NewKitsu()})

	for name, a := range map[string]*app.App{"secondary down": down, "no secondary": none} {
		t.Run(name, func(t *testing.T) {
			got := title(t, a, "12")
			if n := len(got.Seasons[0].Episodes); n != 1106 {
				t.Errorf("One Piece has %d Episodes, want Kitsu's 1106", n)
			}
		})
	}
}

func TestTitleOfMovie(t *testing.T) {
	a, _, _ := newCatalogueApp()

	got := title(t, a, "42586")

	if !got.Movie || got.Seasons != nil || got.Name != "Demon Slayer: Kimetsu no Yaiba - Mugen Train" {
		t.Errorf("Mugen Train = %q, Movie %v, %d Seasons", got.Name, got.Movie, len(got.Seasons))
	}
}

func TestTitleSummarisesInGermanWithRuntimes(t *testing.T) {
	a, _, _ := newCatalogueApp()

	frieren := title(t, a, "46474")
	mugen := title(t, a, "42586")

	if s := frieren.Seasons[0]; !strings.HasPrefix(s.Summary, "Nach dem Sieg über den Dämonenkönig") || s.EpisodeRuntime != 25 {
		t.Errorf("Frieren S1 = %.60q, %d minutes; want TMDB's German summary and 25", s.Summary, s.EpisodeRuntime)
	}
	if !strings.HasPrefix(mugen.Summary, "Tanjirō und seine Gefährten") || mugen.Runtime != 117 {
		t.Errorf("Mugen Train = %.60q, %d minutes; want TMDB's German summary and 117", mugen.Summary, mugen.Runtime)
	}
}

func TestTitleWithoutSecondaryCatalogueHasNoSummaries(t *testing.T) {
	a, _, tmdb := newCatalogueApp()
	tmdb.Down = true

	frieren := title(t, a, "46474")

	// Kitsu's summaries are English, so there are none; its episode length
	// stands in for TMDB's runtimes.
	if s := frieren.Seasons[0]; s.Summary != "" || s.EpisodeRuntime != 24 {
		t.Errorf("Frieren S1 = %.60q, %d minutes; want no summary and Kitsu's 24", s.Summary, s.EpisodeRuntime)
	}
}

func TestSearchAddsAnimeOnlyTheSecondaryCatalogueLists(t *testing.T) {
	a, _, _ := newCatalogueApp()

	results := search(t, a, "bass x machina")

	want := app.SearchResult{
		ID:           "tmdb-tv-314271",
		Name:         "Bass X Machina",
		OriginalName: "Bass X Machina",
		StartDate:    "2026-11-03",
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want only TMDB's Bass X Machina: %+v", len(results), results)
	}
	got := results[0]
	got.CoverURL = ""
	if got != want || results[0].CoverURL == "" {
		t.Errorf("result = %+v, want %+v with a cover", results[0], want)
	}
}

func TestSearchLeavesOutSecondaryListingsOfFoundTitles(t *testing.T) {
	a, _, _ := newCatalogueApp()

	// TMDB's search finds Frieren too; it is the same anime as Kitsu's.
	results := search(t, a, "frieren")

	for _, r := range results {
		if strings.HasPrefix(r.ID, "tmdb-") {
			t.Errorf("result %+v duplicates a Kitsu result", r)
		}
	}
	if len(byID(results, "46474")) != 1 {
		t.Errorf("results = %+v, want Kitsu's Frieren", results)
	}
}

func TestSearchWhenSecondaryCatalogueIsDownUsesPrimaryAlone(t *testing.T) {
	a, _, tmdb := newCatalogueApp()
	tmdb.Down = true

	if results := search(t, a, "frieren"); len(byID(results, "46474")) != 1 {
		t.Errorf("results = %+v, want Kitsu's Frieren", results)
	}
	if results := search(t, a, "bass x machina"); len(results) != 0 {
		t.Errorf("results = %+v, want none", results)
	}
}

func TestTitleOnlyTheSecondaryCatalogueLists(t *testing.T) {
	a, _, _ := newCatalogueApp()

	got := title(t, a, "tmdb-tv-314271")

	if got.Name != "Bass X Machina" || len(got.Seasons) != 1 || len(got.Seasons[0].Episodes) != 6 || !got.StreamingByJustWatch {
		t.Errorf("Bass X Machina = %q, %d Seasons, JustWatch %v", got.Name, len(got.Seasons), got.StreamingByJustWatch)
	}
}

func TestTitleOnlyTheSecondaryCatalogueListsErrors(t *testing.T) {
	a, _, tmdb := newCatalogueApp()
	ctx := context.Background()

	if _, err := a.Title(ctx, "tmdb-tv-1"); !errors.Is(err, app.ErrNoTitle) {
		t.Errorf("unknown TMDB show: err = %v, want ErrNoTitle", err)
	}
	if _, err := a.Title(ctx, "tmdb-tv-x"); !errors.Is(err, app.ErrNoTitle) {
		t.Errorf("malformed id: err = %v, want ErrNoTitle", err)
	}
	tmdb.Down = true
	if _, err := a.Title(ctx, "tmdb-tv-314271"); !errors.Is(err, app.ErrCatalogueUnavailable) {
		t.Errorf("TMDB down: err = %v, want ErrCatalogueUnavailable", err)
	}
	withoutTMDB := app.New(app.Deps{Primary: catalogtest.NewKitsu()})
	if _, err := withoutTMDB.Title(ctx, "tmdb-tv-314271"); !errors.Is(err, app.ErrNoTitle) {
		t.Errorf("no secondary Catalogue: err = %v, want ErrNoTitle", err)
	}
}

// fuzzyMovie is a one-off movie entry for Kitsu's fuzzy hits.
func fuzzyMovie(id, name string, altNames ...string) catalogue.Entry {
	return catalogue.Entry{ID: id, Name: name, AltNames: altNames, Subtype: catalogue.SubtypeMovie, EpisodeCount: 1}
}

func TestSearchHidesHitsTheQueryDoesNotMatch(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()
	kitsu.FuzzyHits = []catalogue.Entry{fuzzyMovie("900001", "Terrace House x Craft Boss")}

	if results := search(t, a, "frieren"); len(byID(results, "900001")) != 0 {
		t.Errorf("results = %+v, want no Terrace House for frieren", results)
	}
	results := search(t, a, "bass x machina")
	if len(results) != 1 || results[0].ID != "tmdb-tv-314271" {
		t.Errorf("results = %+v, want only Bass X Machina", results)
	}
}

func TestSearchMatchesAnyNameIgnoringSpacesCaseAndAccents(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()
	kitsu.FuzzyHits = []catalogue.Entry{
		fuzzyMovie("900002", "Wind Breaker"),
		fuzzyMovie("900003", "Kimetsu no Yaiba: Kyoudai no Kizuna", "鬼滅の刃 兄妹の絆", "Tanjirō and Nezuko"),
	}

	for query, want := range map[string]string{
		"windbreaker":     "900002",
		"WIND breaker":    "900002",
		"兄妹の絆":            "900003",
		"tanjiro nezuko":  "900003",
		"kyoudai kimetsu": "900003",
	} {
		if results := search(t, a, query); len(byID(results, want)) != 1 {
			t.Errorf("search %q: results = %+v, want %s", query, results, want)
		}
	}
}

func TestSearchLeavesOutSecondaryListingsOfFoundTitlesByName(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()
	// Kitsu knows it under another name and without a date TMDB would match.
	kitsu.FuzzyHits = []catalogue.Entry{fuzzyMovie("900004", "Basu x Makina", "Bass X Machina")}

	results := search(t, a, "bass x machina")

	if len(results) != 1 || results[0].ID != "900004" {
		t.Errorf("results = %+v, want only Kitsu's entry, not TMDB's same-named show too", results)
	}
}

func TestTitleHasStreamingServiceLogos(t *testing.T) {
	a, _, _ := newCatalogueApp()

	// Kitsu's links have no logos; TMDB knows Crunchyroll's.
	for _, l := range title(t, a, "46474").Seasons[0].Streaming {
		if l.Site == "Crunchyroll" && !strings.HasPrefix(l.LogoURL, "https://image.tmdb.org/") {
			t.Errorf("Crunchyroll logo = %q, want TMDB's", l.LogoURL)
		}
	}

	withoutTMDB := app.New(app.Deps{Clock: clock.NewFake(time.Now()), Primary: catalogtest.NewKitsu()})
	for _, l := range title(t, withoutTMDB, "46474").Seasons[0].Streaming {
		if l.LogoURL != "" {
			t.Errorf("%s logo = %q without TMDB, want none", l.Site, l.LogoURL)
		}
	}
}

func TestTitleErrors(t *testing.T) {
	a, kitsu, _ := newCatalogueApp()

	for _, id := range []string{"999999", "46301"} { // unknown; a music video
		if _, err := a.Title(context.Background(), id); !errors.Is(err, app.ErrNoTitle) {
			t.Errorf("Title(%s) err = %v, want ErrNoTitle", id, err)
		}
	}

	kitsu.Down = true
	if _, err := a.Title(context.Background(), "48269"); !errors.Is(err, app.ErrCatalogueUnavailable) {
		t.Errorf("Catalogue down: err = %v, want ErrCatalogueUnavailable", err)
	}
}
