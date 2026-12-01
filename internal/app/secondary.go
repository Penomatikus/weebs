package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

// Titles that only the secondary Catalogue lists are known by ids with these
// prefixes and its show or movie id, e.g. "tmdb-tv-314271". Primary Catalogue
// ids are plain numbers, so the two never clash.
const (
	secondaryShowPrefix  = "tmdb-tv-"
	secondaryMoviePrefix = "tmdb-movie-"
)

// secondaryRef points at a show or movie in the secondary Catalogue.
type secondaryRef struct {
	id    int
	movie bool
}

// secondaryID returns the Title id of show.
func secondaryID(show catalogue.Show) string {
	if show.Movie {
		return secondaryMoviePrefix + strconv.Itoa(show.ID)
	}
	return secondaryShowPrefix + strconv.Itoa(show.ID)
}

// parseSecondaryID returns what Title id points at when it is a secondary
// Catalogue id.
func parseSecondaryID(id string) (secondaryRef, bool) {
	for prefix, movie := range map[string]bool{secondaryShowPrefix: false, secondaryMoviePrefix: true} {
		if rest, ok := strings.CutPrefix(id, prefix); ok {
			n, err := strconv.Atoi(rest)
			return secondaryRef{id: n, movie: movie}, err == nil && n > 0
		}
	}
	return secondaryRef{}, false
}

// secondaryTitle builds the Title of ref from the secondary Catalogue alone.
func (a *App) secondaryTitle(ctx context.Context, ref secondaryRef) (Title, error) {
	if a.secondary == nil {
		return Title{}, fmt.Errorf("%w: no secondary Catalogue", ErrNoTitle)
	}
	fetch := a.secondary.FetchShow
	if ref.movie {
		fetch = a.secondary.FetchMovie
	}
	show, err := fetch(ctx, ref.id)
	if errors.Is(err, catalogue.ErrNotFound) {
		return Title{}, fmt.Errorf("%w: %w", ErrNoTitle, err)
	}
	if err != nil {
		return Title{}, fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
	}
	return titlebuilder.BuildFromShow(secondaryID(show), show), nil
}
