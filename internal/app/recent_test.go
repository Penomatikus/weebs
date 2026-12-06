package app_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/testdb"
)

// newRememberingApp returns an App with a database, and a User of it.
func newRememberingApp(t *testing.T) (*app.App, *clock.Fake, app.User) {
	t.Helper()
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	a := app.New(app.Deps{DB: testdb.New(t), Clock: clk})
	u, err := a.CreateUser(context.Background(), "Frieren", "frieren@example.com", "zoltraak-123")
	if err != nil {
		t.Fatal(err)
	}
	return a, clk, u
}

// opened is Title id as its page reports it.
func opened(id, name string) app.RecentTitle {
	return app.RecentTitle{ID: id, Name: name, CoverURL: "https://media.kitsu.app/anime/poster_images/" + id + "/large.jpg", Seasons: 1}
}

// open records that u opened r, a minute after the last one.
func open(t *testing.T, a *app.App, clk *clock.Fake, u app.User, r app.RecentTitle) {
	t.Helper()
	clk.Advance(time.Minute)
	if err := a.RememberTitle(context.Background(), u, r); err != nil {
		t.Fatalf("RememberTitle(%s): %v", r.ID, err)
	}
}

func recentIDs(t *testing.T, a *app.App, u app.User) []string {
	t.Helper()
	recent, err := a.RecentTitles(context.Background(), u)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range recent {
		ids = append(ids, r.ID)
	}
	return ids
}

func TestRecentTitlesAreTheSixLastOpened(t *testing.T) {
	a, clk, u := newRememberingApp(t)

	for _, id := range []string{"46474", "41370", "7442", "48269", "12", "tmdb-tv-314271", "1"} {
		open(t, a, clk, u, opened(id, "Title "+id))
	}

	want := []string{"1", "tmdb-tv-314271", "12", "48269", "7442", "41370"}
	if got := recentIDs(t, a, u); !slices.Equal(got, want) {
		t.Errorf("recent = %v, want the last six, newest first: %v", got, want)
	}
}

func TestRecentTitlesShowEachTitleOnce(t *testing.T) {
	a, clk, u := newRememberingApp(t)

	open(t, a, clk, u, opened("46474", "Frieren"))
	open(t, a, clk, u, opened("41370", "Demon Slayer"))
	open(t, a, clk, u, opened("46474", "Frieren - Nach dem Ende der Reise"))

	recent, err := a.RecentTitles(context.Background(), u)
	if err != nil {
		t.Fatal(err)
	}
	want := []app.RecentTitle{opened("46474", "Frieren - Nach dem Ende der Reise"), opened("41370", "Demon Slayer")}
	if !slices.Equal(recent, want) {
		t.Errorf("recent = %+v, want Frieren moved to the front with its latest name, then Demon Slayer", recent)
	}
}

func TestRecentTitlesArePerUser(t *testing.T) {
	a, clk, frieren := newRememberingApp(t)
	himmel, err := a.CreateUser(context.Background(), "Himmel", "himmel@example.com", "hero-of-the-north")
	if err != nil {
		t.Fatal(err)
	}

	open(t, a, clk, frieren, opened("46474", "Frieren"))

	if got := recentIDs(t, a, himmel); len(got) != 0 {
		t.Errorf("Himmel's recent = %v, want none", got)
	}
}

func TestRememberTitleRejectsInvalidTitles(t *testing.T) {
	a, _, u := newRememberingApp(t)
	valid := opened("46474", "Frieren")

	for name, change := range map[string]func(*app.RecentTitle){
		"no id":            func(r *app.RecentTitle) { r.ID = "" },
		"no name":          func(r *app.RecentTitle) { r.Name = "" },
		"script cover":     func(r *app.RecentTitle) { r.CoverURL = "javascript:alert(1)" },
		"plain http cover": func(r *app.RecentTitle) { r.CoverURL = "http://example.com/x.jpg" },
		"negative seasons": func(r *app.RecentTitle) { r.Seasons = -1 },
		"overlong id":      func(r *app.RecentTitle) { r.ID = string(make([]byte, 101)) },
	} {
		r := valid
		change(&r)
		if err := a.RememberTitle(context.Background(), u, r); !errors.Is(err, app.ErrInvalidRecentTitle) {
			t.Errorf("%s: err = %v, want ErrInvalidRecentTitle", name, err)
		}
	}
	if got := recentIDs(t, a, u); len(got) != 0 {
		t.Errorf("recent = %v, want none", got)
	}
}
