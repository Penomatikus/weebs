package app_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/testdb"
)

// popularBeyondFixtures are anime Kitsu ranks as popular that the fixtures
// don't record, as Kitsu names them.
var popularBeyondFixtures = []catalogue.Entry{
	{ID: "8271", Name: "Tokyo Ghoul", AltNames: []string{"東京喰種-トーキョーグール-", "Toukyou Kushu"}},
	{ID: "43321", Name: "Tokyo Revengers", AltNames: []string{"東京リベンジャーズ"}},
	{ID: "13929", Name: "Tokyo Ghoul:re", AltNames: []string{"東京喰種トーキョーグール：re"}},
	{ID: "47271", Name: "Wind Breaker", AltNames: []string{"WIND BREAKER"}},
	// "to kill" is as close to "tokio gul" as "Tokyo Ghoul" is, but the
	// whole name isn't.
	{ID: "90001", Name: "Dressed to Kill"},
}

func searchAll(t *testing.T, a *app.App, query string) app.SearchResults {
	t.Helper()
	found, err := a.Search(context.Background(), query)
	if err != nil {
		t.Fatalf("Search(%q): %v", query, err)
	}
	return found
}

func newSuggestingApp(t *testing.T) *app.App {
	t.Helper()
	a, kitsu, _ := newCatalogueApp()
	kitsu.MorePopular = popularBeyondFixtures
	if err := a.RefreshNames(context.Background()); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSearchSuggestsNamesForMisspelledQueries(t *testing.T) {
	a := newSuggestingApp(t)

	tests := []struct {
		query string
		want  []string
	}{
		// Tokyo Ghoul:re only extends Tokyo Ghoul, whose search finds it
		// too; Tokyo Revengers is too different.
		{"tokio gul", []string{"Tokyo Ghoul"}},
		{"windbreaker", []string{"Wind Breaker"}},
		// A part of a longer name counts: Frieren's names hold "Frieren".
		{"frirren", []string{"Sousou no Frieren"}},
	}
	for _, tt := range tests {
		found := searchAll(t, a, tt.query)
		if len(found.Results) != 0 || !slices.Equal(found.Suggestions, tt.want) {
			t.Errorf("search %q = %d results, suggestions %q; want none and %q", tt.query, len(found.Results), found.Suggestions, tt.want)
		}
	}
}

func TestSearchSuggestsNothingWhenItFindsSomething(t *testing.T) {
	a := newSuggestingApp(t)

	if found := searchAll(t, a, "frieren"); len(found.Results) == 0 || found.Suggestions != nil {
		t.Errorf("search frieren = %d results, suggestions %q; want results and no suggestions", len(found.Results), found.Suggestions)
	}
}

func TestSearchSuggestsNothingForShortOrUnlikeQueries(t *testing.T) {
	a := newSuggestingApp(t)

	for _, query := range []string{"tok", "qwertzuiop"} {
		if found := searchAll(t, a, query); found.Suggestions != nil {
			t.Errorf("search %q suggests %q, want nothing", query, found.Suggestions)
		}
	}
}

func TestSearchSuggestsFromTheStoredNameList(t *testing.T) {
	db := testdb.New(t)
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	before := catalogtest.NewKitsu()
	before.MorePopular = popularBeyondFixtures
	if err := app.New(app.Deps{DB: db, Clock: clk, Primary: before}).RefreshNames(context.Background()); err != nil {
		t.Fatal(err)
	}

	// After a restart, the list comes from the database, not from Kitsu,
	// which ranks other anime by now.
	clk.Advance(time.Hour)
	restarted := app.New(app.Deps{DB: db, Clock: clk, Primary: catalogtest.NewKitsu(), Secondary: catalogtest.NewTMDB()})

	if found := searchAll(t, restarted, "tokio gul"); !slices.Contains(found.Suggestions, "Tokyo Ghoul") {
		t.Errorf("suggestions = %q, want Tokyo Ghoul from the stored list", found.Suggestions)
	}
}
