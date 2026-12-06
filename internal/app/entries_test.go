package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/testdb"
)

// newEntriesApp returns an App with a database and the recorded Catalogue,
// whose Kitsu can be taken down.
func newEntriesApp(t *testing.T) (*app.App, *catalogtest.Kitsu) {
	t.Helper()
	kitsu := catalogtest.NewKitsu()
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return app.New(app.Deps{DB: testdb.New(t), Clock: clk, Primary: kitsu, Secondary: catalogtest.NewTMDB()}), kitsu
}

func add(t *testing.T, a *app.App, u app.User, groupID int64, titleID string, sel app.Selection) []app.EntrySummary {
	t.Helper()
	added, err := a.AddToEntries(context.Background(), u, groupID, titleID, sel)
	if err != nil {
		t.Fatalf("AddToEntries(%s, %+v): %v", titleID, sel, err)
	}
	return added
}

func entry(t *testing.T, a *app.App, u app.User, id int64) app.Entry {
	t.Helper()
	e, err := a.Entry(context.Background(), u, id)
	if err != nil {
		t.Fatalf("Entry(%d): %v", id, err)
	}
	return e
}

var allSeasons = app.Selection{AllSeasons: true}

func TestAddAllSeasonsToAPersonalEntry(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")

	added := add(t, a, frieren, 0, "46474", allSeasons)

	want := app.EntrySummary{
		ID: added[0].ID, Owner: "Frieren", TitleID: "46474", Name: "Frieren - Nach dem Ende der Reise",
		CoverURL: added[0].CoverURL, Seasons: 3, TitleSeasons: 3, Status: app.StatusPlanning,
	}
	if len(added) != 1 || added[0] != want || want.CoverURL == "" {
		t.Errorf("added = %+v, want %+v with a cover", added, want)
	}
	if list, _ := a.Entries(context.Background(), frieren, 0); len(list) != 1 || list[0] != want {
		t.Errorf("personal entries = %+v", list)
	}
}

func TestSeasonsAddedLaterJoinTheSameEntry(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")

	// Season 2's id finds the Frieren Title too.
	first := add(t, a, frieren, 0, "49240", app.Selection{Seasons: []string{"49240"}})
	second := add(t, a, frieren, 0, "46474", app.Selection{Seasons: []string{"46474"}})

	if first[0].ID != second[0].ID || second[0].Seasons != 2 {
		t.Fatalf("first %+v, second %+v; want one Entry with two Seasons", first, second)
	}
	if got := entry(t, a, frieren, first[0].ID).SeasonIDs; !slices.Equal(got, []string{"46474", "49240"}) {
		t.Errorf("seasons = %v, want them in the Title's order", got)
	}
}

func TestAllAddsRelatedTitlesToEntriesOfTheirOwn(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	title, err := a.Title(context.Background(), "41370")
	if err != nil {
		t.Fatal(err)
	}

	added := add(t, a, frieren, 0, "41370", app.Selection{AllSeasons: true, AllRelated: true})

	if len(added) != 1+len(title.Related) {
		t.Fatalf("added %d Entries, want Demon Slayer and its %d Related Titles: %+v", len(added), len(title.Related), added)
	}
	for _, e := range added {
		if e.Movie && e.Seasons != 0 || !e.Movie && e.Seasons != e.TitleSeasons {
			t.Errorf("%s covers %d of %d Seasons, Movie %v", e.Name, e.Seasons, e.TitleSeasons, e.Movie)
		}
	}
	mugen := slices.IndexFunc(added, func(e app.EntrySummary) bool { return e.TitleID == "42586" })
	if mugen < 0 || !added[mugen].Movie {
		t.Errorf("Mugen Train isn't among the Movies added: %+v", added)
	}
}

func TestTitleEntriesShowWhatEachListHas(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()
	title, err := a.Title(ctx, "41370")
	if err != nil {
		t.Fatal(err)
	}
	first, second := title.Seasons[0].ID, title.Seasons[1].ID
	add(t, a, frieren, 0, "41370", app.Selection{Seasons: []string{second, first}})
	add(t, a, frieren, g.ID, "41370", app.Selection{Related: []string{"42586"}})
	add(t, a, frieren, 0, "46474", allSeasons)

	// Asked for Demon Slayer and its Related Title Mugen Train, not Frieren.
	where, err := a.TitleEntries(ctx, frieren, "41370", "42586")
	if err != nil {
		t.Fatal(err)
	}

	type got struct {
		title   string
		group   int64
		seasons []string
	}
	var have []got
	for _, e := range where {
		have = append(have, got{e.TitleID, e.GroupID, e.SeasonIDs})
	}
	want := []got{{"41370", 0, []string{first, second}}, {"42586", g.ID, nil}}
	if !slices.EqualFunc(have, want, func(a, b got) bool {
		return a.title == b.title && a.group == b.group && slices.Equal(a.seasons, b.seasons)
	}) {
		t.Errorf("title entries = %+v, want %+v", have, want)
	}
}

func TestBadSelections(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	ctx := context.Background()

	for _, tt := range []struct {
		title string
		sel   app.Selection
		want  error
	}{
		{"46474", app.Selection{}, app.ErrEmptySelection},
		{"46474", app.Selection{Seasons: []string{"41370"}}, app.ErrUnknownSeason},
		{"46474", app.Selection{Related: []string{"42586"}}, app.ErrUnknownRelated},
		{"42586", app.Selection{Seasons: []string{"42586"}}, app.ErrUnknownSeason},
		{"99999999", allSeasons, app.ErrNoTitle},
	} {
		if _, err := a.AddToEntries(ctx, frieren, 0, tt.title, tt.sel); !errors.Is(err, tt.want) {
			t.Errorf("AddToEntries(%s, %+v): err = %v, want %v", tt.title, tt.sel, err, tt.want)
		}
	}
}

func TestGroupEntries(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren, stark := newUser(t, a, "Frieren"), newUser(t, a, "Stark")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()

	added := add(t, a, frieren, g.ID, "46474", allSeasons)
	if e := added[0]; e.GroupID != g.ID || e.GroupName != "Heldentruppe" || e.Owner != "" || !e.HiddenScores {
		t.Errorf("group entry = %+v, want Heldentruppe's with Hidden Scores", e)
	}
	// A Group watches a Movie together, so its Scores are never hidden.
	movie := add(t, a, frieren, g.ID, "42586", allSeasons)[0]
	if !movie.Movie || movie.HiddenScores {
		t.Errorf("movie entry = %+v, want a Movie without Hidden Scores", movie)
	}
	if err := a.SetHiddenScores(ctx, frieren, movie.ID, true); !errors.Is(err, app.ErrMovie) {
		t.Errorf("hiding a Movie's Scores: err = %v, want ErrMovie", err)
	}
	if list, _ := a.Entries(ctx, frieren, g.ID); len(list) != 2 {
		t.Errorf("group entries = %+v, want two", list)
	}
	if personal, _ := a.Entries(ctx, frieren, 0); len(personal) != 0 {
		t.Errorf("personal entries = %+v, want none", personal)
	}
	// Outsiders can't add to, list or open the Group's Entries.
	if _, err := a.AddToEntries(ctx, stark, g.ID, "46474", allSeasons); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("outsider adding: err = %v, want ErrNoGroup", err)
	}
	if _, err := a.Entries(ctx, stark, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("outsider listing: err = %v, want ErrNoGroup", err)
	}
	if _, err := a.Entry(ctx, stark, added[0].ID); !errors.Is(err, app.ErrNoEntry) {
		t.Errorf("outsider opening: err = %v, want ErrNoEntry", err)
	}
	where, _ := a.TitleEntries(ctx, frieren, "46474")
	if len(where) != 1 || where[0].GroupID != g.ID {
		t.Errorf("Frieren is in %+v, want Heldentruppe's Entry", where)
	}
}

func TestGroupEntryRules(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()
	id := add(t, a, frieren, g.ID, "46474", allSeasons)[0].ID

	if err := a.SetHiddenScores(ctx, frieren, id, false); err != nil {
		t.Fatalf("switching Hidden Scores in Planning: %v", err)
	}
	if err := a.SetEntryPrivate(ctx, frieren, id, true); !errors.Is(err, app.ErrNotPersonal) {
		t.Errorf("Private on a Group Entry: err = %v, want ErrNotPersonal", err)
	}
	if err := a.SetEntryStatus(ctx, frieren, id, "binging"); !errors.Is(err, app.ErrInvalidStatus) {
		t.Errorf("unknown Status: err = %v, want ErrInvalidStatus", err)
	}
	if err := a.SetEntryStatus(ctx, frieren, id, app.StatusWatching); err != nil {
		t.Fatal(err)
	}
	// Out of Planning, Hidden Scores is fixed and the Entry can only be
	// Dropped, not deleted.
	if err := a.SetHiddenScores(ctx, frieren, id, true); !errors.Is(err, app.ErrNotPlanning) {
		t.Errorf("Hidden Scores while Watching: err = %v, want ErrNotPlanning", err)
	}
	if err := a.DeleteEntry(ctx, frieren, id); !errors.Is(err, app.ErrNotPlanning) {
		t.Errorf("deleting while Watching: err = %v, want ErrNotPlanning", err)
	}
	if err := a.SetEntryStatus(ctx, frieren, id, app.StatusDropped); err != nil {
		t.Fatal(err)
	}
	if e := entry(t, a, frieren, id); e.Status != app.StatusDropped || e.HiddenScores {
		t.Errorf("entry = %+v, want Dropped with Hidden Scores off", e.EntrySummary)
	}
	if err := a.SetEntryStatus(ctx, frieren, id, app.StatusPlanning); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteEntry(ctx, frieren, id); err != nil {
		t.Errorf("deleting in Planning: %v", err)
	}
}

func TestPersonalEntryRules(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	ctx := context.Background()
	id := add(t, a, frieren, 0, "46474", allSeasons)[0].ID

	if err := a.SetHiddenScores(ctx, frieren, id, true); !errors.Is(err, app.ErrNotGroupEntry) {
		t.Errorf("Hidden Scores on a Personal Entry: err = %v, want ErrNotGroupEntry", err)
	}
	if err := a.RemoveSeason(ctx, frieren, id, "50629"); err != nil {
		t.Fatalf("removing Season 3: %v", err)
	}
	if err := a.RemoveSeason(ctx, frieren, id, "50629"); !errors.Is(err, app.ErrUnknownSeason) {
		t.Errorf("removing it again: err = %v, want ErrUnknownSeason", err)
	}
	if err := a.RemoveSeason(ctx, frieren, id, "49240"); err != nil {
		t.Fatal(err)
	}
	if err := a.RemoveSeason(ctx, frieren, id, "46474"); !errors.Is(err, app.ErrLastSeason) {
		t.Errorf("removing the last Season: err = %v, want ErrLastSeason", err)
	}
	// A Personal Entry can be deleted in any Status.
	if err := a.SetEntryStatus(ctx, frieren, id, app.StatusCompleted); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteEntry(ctx, frieren, id); err != nil {
		t.Errorf("deleting a Completed Personal Entry: %v", err)
	}
}

func TestPersonalEntriesAreVisibleToGroupMatesUnlessPrivate(t *testing.T) {
	a, _ := newEntriesApp(t)
	frieren, fern, stark := newUser(t, a, "Frieren"), newUser(t, a, "Fern"), newUser(t, a, "Stark")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()
	if _, err := a.AcceptInvite(ctx, fern, newInvite(t, a, frieren, g.ID).Token); err != nil {
		t.Fatal(err)
	}
	id := add(t, a, frieren, 0, "46474", allSeasons)[0].ID

	if e, err := a.Entry(ctx, fern, id); err != nil || e.Owner != "Frieren" {
		t.Errorf("Fern opening Frieren's Entry: %+v, %v", e.EntrySummary, err)
	}
	if _, err := a.Entry(ctx, stark, id); !errors.Is(err, app.ErrNoEntry) {
		t.Errorf("Stark, who shares no Group: err = %v, want ErrNoEntry", err)
	}
	// Seeing isn't changing.
	if err := a.SetEntryStatus(ctx, fern, id, app.StatusDropped); !errors.Is(err, app.ErrNoEntry) {
		t.Errorf("Fern changing Frieren's Entry: err = %v, want ErrNoEntry", err)
	}
	if err := a.SetEntryPrivate(ctx, frieren, id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Entry(ctx, fern, id); !errors.Is(err, app.ErrNoEntry) {
		t.Errorf("Fern opening the Private Entry: err = %v, want ErrNoEntry", err)
	}
}

func TestEntriesUseWeebsCopyOfTheTitle(t *testing.T) {
	a, kitsu := newEntriesApp(t)
	frieren := newUser(t, a, "Frieren")
	id := add(t, a, frieren, 0, "46474", allSeasons)[0].ID

	kitsu.Down = true

	if e := entry(t, a, frieren, id); len(e.Title.Seasons) != 3 || e.Title.Name != "Frieren - Nach dem Ende der Reise" {
		t.Errorf("entry's Title = %q with %d Seasons", e.Title.Name, len(e.Title.Seasons))
	}
	if title, err := a.Title(context.Background(), "46474"); err != nil || title.Name != "Frieren - Nach dem Ende der Reise" {
		t.Errorf("Title page with Kitsu down: %q, %v", title.Name, err)
	}
}
