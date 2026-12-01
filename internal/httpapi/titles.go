package httpapi

import (
	"errors"
	"net/http"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue"
)

// searchResultResponse is one result of GET /api/titles.
type searchResultResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	OriginalName string `json:"originalName"`
	CoverURL     string `json:"coverUrl,omitempty"`
	StartDate    string `json:"startDate,omitempty"`
	Movie        bool   `json:"movie"`
	Seasons      int    `json:"seasons"`
}

// titleResponse is the body of GET /api/titles/{id}.
type titleResponse struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	OriginalName string              `json:"originalName"`
	StartDate    string              `json:"startDate,omitempty"`
	CoverURL     string              `json:"coverUrl,omitempty"`
	Movie        bool                `json:"movie"`
	Summary      string              `json:"summary,omitempty"`
	Runtime      int                 `json:"runtime,omitempty"`
	Streaming    []streamingResponse `json:"streaming"`
	// StreamingByJustWatch asks the UI to credit JustWatch for the
	// streaming services.
	StreamingByJustWatch bool                   `json:"streamingByJustWatch,omitempty"`
	Seasons              []seasonResponse       `json:"seasons"`
	Related              []relatedTitleResponse `json:"related"`
}

type seasonResponse struct {
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	StartDate      string              `json:"startDate,omitempty"`
	CoverURL       string              `json:"coverUrl,omitempty"`
	Summary        string              `json:"summary,omitempty"`
	EpisodeRuntime int                 `json:"episodeRuntime,omitempty"`
	Parts          int                 `json:"parts,omitempty"`
	Episodes       []episodeResponse   `json:"episodes"`
	Streaming      []streamingResponse `json:"streaming"`
}

type episodeResponse struct {
	Number  int    `json:"number"`
	Title   string `json:"title,omitempty"`
	AirDate string `json:"airDate,omitempty"`
	Runtime int    `json:"runtime,omitempty"`
	Part    int    `json:"part,omitempty"`
}

type streamingResponse struct {
	Site    string `json:"site"`
	URL     string `json:"url"`
	LogoURL string `json:"logoUrl,omitempty"`
}

type relatedTitleResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartDate string `json:"startDate,omitempty"`
	CoverURL  string `json:"coverUrl,omitempty"`
	Movie     bool   `json:"movie"`
}

// searchResponse is the body of GET /api/titles.
type searchResponse struct {
	Results     []searchResultResponse `json:"results"`
	Suggestions []string               `json:"suggestions"`
}

// recentTitleResponse is one Title of GET /api/recent, and the body of POST
// /api/recent.
type recentTitleResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CoverURL string `json:"coverUrl,omitempty"`
	Movie    bool   `json:"movie"`
	Seasons  int    `json:"seasons"`
}

// showcaseResponse is the body of GET /api/showcase.
type showcaseResponse struct {
	Covers []string `json:"covers"`
}

// routeTitles registers search, the Title page, the User's recently viewed
// Titles and the Showcase. All need a signed-in User.
func routeTitles(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("GET /api/titles", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(w, r, a); !ok {
			return
		}
		found, err := a.Search(r.Context(), r.URL.Query().Get("q"))
		if err != nil {
			catalogueError(w, r, err)
			return
		}
		suggestions := found.Suggestions
		if suggestions == nil {
			suggestions = []string{}
		}
		writeJSON(w, http.StatusOK, searchResponse{
			Results:     mapSlice(found.Results, newSearchResultResponse),
			Suggestions: suggestions,
		})
	})

	mux.HandleFunc("GET /api/titles/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(w, r, a); !ok {
			return
		}
		t, err := a.Title(r.Context(), r.PathValue("id"))
		if err != nil {
			catalogueError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, newTitleResponse(t))
	})

	mux.HandleFunc("GET /api/recent", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		recent, err := a.RecentTitles(r.Context(), u)
		if err != nil {
			internalError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, mapSlice(recent, newRecentTitleResponse))
	})

	// The Title page reports the Title it shows; preloading a page, which
	// the frontend does when the pointer rests on a link, doesn't.
	mux.HandleFunc("POST /api/recent", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		var req recentTitleResponse
		if !decodeJSON(w, r, &req) {
			return
		}
		err := a.RememberTitle(r.Context(), u, app.RecentTitle{
			ID: req.ID, Name: req.Name, CoverURL: req.CoverURL, Movie: req.Movie, Seasons: req.Seasons,
		})
		if errors.Is(err, app.ErrInvalidRecentTitle) {
			writeError(w, http.StatusBadRequest, "invalid Title")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/showcase", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser(w, r, a); !ok {
			return
		}
		covers, err := a.Showcase(r.Context())
		if err != nil {
			catalogueError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, showcaseResponse{Covers: covers})
	})
}

// catalogueError answers for an error from Search, Title or Showcase.
func catalogueError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrNoTitle):
		writeError(w, http.StatusNotFound, "no such Title")
	case errors.Is(err, app.ErrCatalogueUnavailable):
		writeError(w, http.StatusServiceUnavailable, "the Catalogue is unavailable, try again later")
	default:
		internalError(w, r, err)
	}
}

func newRecentTitleResponse(r app.RecentTitle) recentTitleResponse {
	return recentTitleResponse{ID: r.ID, Name: r.Name, CoverURL: r.CoverURL, Movie: r.Movie, Seasons: r.Seasons}
}

func newSearchResultResponse(r app.SearchResult) searchResultResponse {
	return searchResultResponse{
		ID:           r.ID,
		Name:         r.Name,
		OriginalName: r.OriginalName,
		CoverURL:     r.CoverURL,
		StartDate:    r.StartDate,
		Movie:        r.Movie,
		Seasons:      r.Seasons,
	}
}

func newTitleResponse(t app.Title) titleResponse {
	return titleResponse{
		ID:           t.ID,
		Name:         t.Name,
		OriginalName: t.OriginalName,
		StartDate:    t.StartDate,
		CoverURL:     t.CoverURL,
		Movie:        t.Movie,
		Summary:      t.Summary,
		Runtime:      t.Runtime,
		Streaming:    mapSlice(t.Streaming, newStreamingResponse),

		StreamingByJustWatch: t.StreamingByJustWatch,
		Seasons:              mapSlice(t.Seasons, newSeasonResponse),
		Related:              mapSlice(t.Related, newRelatedTitleResponse),
	}
}

func newSeasonResponse(s app.Season) seasonResponse {
	return seasonResponse{
		ID:             s.ID,
		Name:           s.Name,
		StartDate:      s.StartDate,
		CoverURL:       s.CoverURL,
		Summary:        s.Summary,
		EpisodeRuntime: s.EpisodeRuntime,
		Parts:          s.Parts,
		Episodes:       mapSlice(s.Episodes, newEpisodeResponse),
		Streaming:      mapSlice(s.Streaming, newStreamingResponse),
	}
}

func newEpisodeResponse(e app.Episode) episodeResponse {
	return episodeResponse{Number: e.Number, Title: e.Title, AirDate: e.AirDate, Runtime: e.Runtime, Part: e.Part}
}

func newStreamingResponse(l catalogue.StreamingLink) streamingResponse {
	return streamingResponse{Site: l.Site, URL: l.URL, LogoURL: l.LogoURL}
}

func newRelatedTitleResponse(r app.RelatedTitle) relatedTitleResponse {
	return relatedTitleResponse{ID: r.ID, Name: r.Name, StartDate: r.StartDate, CoverURL: r.CoverURL, Movie: r.Movie}
}

// mapSlice applies f to each element of s. It never returns nil, so empty
// lists encode as [] rather than null.
func mapSlice[S, T any](s []S, f func(S) T) []T {
	out := make([]T, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}
