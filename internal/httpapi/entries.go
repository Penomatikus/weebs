package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Penomatikus/weebs/internal/app"
)

// addRequest is the body of POST /api/entries.
type addRequest struct {
	// GroupID is the Group whose Entries to add to; absent or 0 for the
	// User's Personal Entries.
	GroupID    int64    `json:"groupId"`
	TitleID    string   `json:"titleId"`
	AllSeasons bool     `json:"allSeasons"`
	Seasons    []string `json:"seasons"`
	AllRelated bool     `json:"allRelated"`
	Related    []string `json:"related"`
}

// entryChange is the body of PATCH /api/entries/{id}; absent fields stay as
// they are.
type entryChange struct {
	Status       *app.Status `json:"status"`
	Private      *bool       `json:"private"`
	HiddenScores *bool       `json:"hiddenScores"`
}

// entrySummaryResponse is an Entry in lists.
type entrySummaryResponse struct {
	ID           int64      `json:"id"`
	GroupID      int64      `json:"groupId,omitempty"`
	GroupName    string     `json:"groupName,omitempty"`
	Owner        string     `json:"owner,omitempty"`
	TitleID      string     `json:"titleId"`
	Name         string     `json:"name"`
	CoverURL     string     `json:"coverUrl,omitempty"`
	Movie        bool       `json:"movie"`
	Seasons      int        `json:"seasons"`
	TitleSeasons int        `json:"titleSeasons"`
	Status       app.Status `json:"status"`
	Private      bool       `json:"private"`
	HiddenScores bool       `json:"hiddenScores"`
}

// titleEntryResponse is an Entry in the body of GET /api/titles/{id}/entries.
type titleEntryResponse struct {
	entrySummaryResponse
	// SeasonIDs are the Seasons the Entry covers; [] for a Movie.
	SeasonIDs []string `json:"seasonIds"`
}

// entryResponse is the body of GET /api/entries/{id}.
type entryResponse struct {
	entrySummaryResponse
	Title     titleResponse `json:"title"`
	SeasonIDs []string      `json:"seasonIds"`
}

// routeEntries registers the Entry endpoints. All need a signed-in User.
func routeEntries(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("POST /api/entries", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		var req addRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		added, err := a.AddToEntries(r.Context(), u, req.GroupID, req.TitleID, app.Selection{
			AllSeasons: req.AllSeasons, Seasons: req.Seasons, AllRelated: req.AllRelated, Related: req.Related,
		})
		if err != nil {
			entryError(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, mapSlice(added, newEntrySummaryResponse))
	})

	mux.HandleFunc("GET /api/entries", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		var groupID int64
		if g := r.URL.Query().Get("group"); g != "" {
			id, err := strconv.ParseInt(g, 10, 64)
			if err != nil || id <= 0 {
				writeError(w, http.StatusNotFound, "no such group")
				return
			}
			groupID = id
		}
		entries, err := a.Entries(r.Context(), u, groupID)
		if err != nil {
			entryError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, mapSlice(entries, newEntrySummaryResponse))
	})

	mux.HandleFunc("GET /api/titles/{id}/entries", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		// ?related=a,b adds the Entries of the Title's Related Titles a and b.
		titleIDs := []string{r.PathValue("id")}
		for id := range strings.SplitSeq(r.URL.Query().Get("related"), ",") {
			if id != "" {
				titleIDs = append(titleIDs, id)
			}
		}
		entries, err := a.TitleEntries(r.Context(), u, titleIDs...)
		if err != nil {
			entryError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, mapSlice(entries, newTitleEntryResponse))
	})

	mux.HandleFunc("GET /api/entries/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndEntryID(w, r, a)
		if !ok {
			return
		}
		e, err := a.Entry(r.Context(), u, id)
		if err != nil {
			entryError(w, r, err)
			return
		}
		seasonIDs := e.SeasonIDs
		if seasonIDs == nil {
			seasonIDs = []string{}
		}
		writeJSON(w, http.StatusOK, entryResponse{
			entrySummaryResponse: newEntrySummaryResponse(e.EntrySummary),
			Title:                newTitleResponse(e.Title),
			SeasonIDs:            seasonIDs,
		})
	})

	mux.HandleFunc("PATCH /api/entries/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndEntryID(w, r, a)
		if !ok {
			return
		}
		var req entryChange
		if !decodeJSON(w, r, &req) {
			return
		}
		if err := changeEntry(r, a, u, id, req); err != nil {
			entryError(w, r, err)
			return
		}
		e, err := a.Entry(r.Context(), u, id)
		if err != nil {
			entryError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, newEntrySummaryResponse(e.EntrySummary))
	})

	mux.HandleFunc("DELETE /api/entries/{id}/seasons/{season}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndEntryID(w, r, a)
		if !ok {
			return
		}
		if err := a.RemoveSeason(r.Context(), u, id, r.PathValue("season")); err != nil {
			entryError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("DELETE /api/entries/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndEntryID(w, r, a)
		if !ok {
			return
		}
		if err := a.DeleteEntry(r.Context(), u, id); err != nil {
			entryError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// changeEntry applies the fields of req that are set, Status last, so
// Hidden Scores can still be switched in the same request that leaves
// Planning.
func changeEntry(r *http.Request, a *app.App, u app.User, id int64, req entryChange) error {
	ctx := r.Context()
	if req.Private != nil {
		if err := a.SetEntryPrivate(ctx, u, id, *req.Private); err != nil {
			return err
		}
	}
	if req.HiddenScores != nil {
		if err := a.SetHiddenScores(ctx, u, id, *req.HiddenScores); err != nil {
			return err
		}
	}
	if req.Status != nil {
		return a.SetEntryStatus(ctx, u, id, *req.Status)
	}
	return nil
}

// userAndEntryID returns the signed-in User and the Entry id in the path.
// When either is missing it writes the error response and returns false.
func userAndEntryID(w http.ResponseWriter, r *http.Request, a *app.App) (app.User, int64, bool) {
	u, ok := currentUser(w, r, a)
	if !ok {
		return app.User{}, 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "no such entry")
		return app.User{}, 0, false
	}
	return u, id, true
}

// entryError answers for an error from the Entry part of the App API.
func entryError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrNoEntry):
		writeError(w, http.StatusNotFound, "no such entry")
	case errors.Is(err, app.ErrNoGroup):
		writeError(w, http.StatusNotFound, "no such group")
	case errors.Is(err, app.ErrEmptySelection):
		writeError(w, http.StatusBadRequest, "nothing selected")
	case errors.Is(err, app.ErrUnknownSeason):
		writeError(w, http.StatusBadRequest, "no such season")
	case errors.Is(err, app.ErrUnknownRelated):
		writeError(w, http.StatusBadRequest, "no such related title")
	case errors.Is(err, app.ErrInvalidStatus):
		writeError(w, http.StatusBadRequest, "invalid status")
	case errors.Is(err, app.ErrNotPlanning):
		writeError(w, http.StatusConflict, "entry is not in planning")
	case errors.Is(err, app.ErrLastSeason):
		writeError(w, http.StatusConflict, "entry's last season")
	case errors.Is(err, app.ErrNotPersonal):
		writeError(w, http.StatusBadRequest, "not a personal entry")
	case errors.Is(err, app.ErrNotGroupEntry):
		writeError(w, http.StatusBadRequest, "not a group entry")
	case errors.Is(err, app.ErrMovie):
		writeError(w, http.StatusBadRequest, "movies never hide scores")
	default:
		catalogueError(w, r, err)
	}
}

// newTitleEntryResponse writes e for the Title page, its Seasons [] rather
// than null when it covers none.
func newTitleEntryResponse(e app.TitleEntry) titleEntryResponse {
	seasons := e.SeasonIDs
	if seasons == nil {
		seasons = []string{}
	}
	return titleEntryResponse{entrySummaryResponse: newEntrySummaryResponse(e.EntrySummary), SeasonIDs: seasons}
}

func newEntrySummaryResponse(e app.EntrySummary) entrySummaryResponse {
	return entrySummaryResponse{
		ID: e.ID, GroupID: e.GroupID, GroupName: e.GroupName, Owner: e.Owner,
		TitleID: e.TitleID, Name: e.Name, CoverURL: e.CoverURL, Movie: e.Movie,
		Seasons: e.Seasons, TitleSeasons: e.TitleSeasons,
		Status: e.Status, Private: e.Private, HiddenScores: e.HiddenScores,
	}
}
