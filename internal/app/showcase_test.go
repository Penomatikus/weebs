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
)

// newShowcaseApp returns an App on the recorded Kitsu fixtures with a fake
// Clock. The Showcase doesn't touch weebs' database, so it has none.
func newShowcaseApp() (*app.App, *catalogtest.Kitsu, *clock.Fake) {
	kitsu := catalogtest.NewKitsu()
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return app.New(app.Deps{Clock: clk, Primary: kitsu}), kitsu, clk
}

func showcase(t *testing.T, a *app.App) []string {
	t.Helper()
	covers, err := a.Showcase(context.Background())
	if err != nil {
		t.Fatalf("Showcase: %v", err)
	}
	return covers
}

func TestShowcaseShowsCoversOfPopularAnime(t *testing.T) {
	a, _, _ := newShowcaseApp()

	covers := showcase(t, a)

	// The fake lists the entry of each of the six Kitsu fixtures as popular.
	if len(covers) != 6 {
		t.Fatalf("got %d covers, want 6: %v", len(covers), covers)
	}
	if slices.Contains(covers, "") {
		t.Errorf("covers include an empty URL: %v", covers)
	}
}

func TestShowcaseIsKeptWhenCatalogueGoesDown(t *testing.T) {
	a, kitsu, clk := newShowcaseApp()
	want := showcase(t, a)

	kitsu.Down = true
	if got := showcase(t, a); !slices.Equal(got, want) {
		t.Errorf("within a day: covers = %v, want %v", got, want)
	}

	clk.Advance(48 * time.Hour)
	if got := showcase(t, a); !slices.Equal(got, want) {
		t.Errorf("after two days with Kitsu down: covers = %v, want the old ones %v", got, want)
	}
}

func TestShowcaseFailsWhenCatalogueIsDownFromTheStart(t *testing.T) {
	a, kitsu, _ := newShowcaseApp()
	kitsu.Down = true

	_, err := a.Showcase(context.Background())

	if !errors.Is(err, app.ErrCatalogueUnavailable) {
		t.Errorf("err = %v, want ErrCatalogueUnavailable", err)
	}
}
