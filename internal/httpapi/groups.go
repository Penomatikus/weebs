package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
)

// groupResponse is a Group in lists and the body of POST /api/groups.
type groupResponse struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Members int    `json:"members"`
}

// groupDetailsResponse is the body of GET /api/groups/{id}.
type groupDetailsResponse struct {
	groupResponse
	MemberList []memberResponse `json:"memberList"`
}

type memberResponse struct {
	Username string    `json:"username"`
	JoinedAt time.Time `json:"joinedAt"`
}

// groupRequest is the body of POST /api/groups and PATCH /api/groups/{id}.
type groupRequest struct {
	Name string `json:"name"`
}

// routeGroups registers the Group endpoints. All need a signed-in User, and
// Groups they aren't a Member of answer as if they didn't exist.
func routeGroups(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("GET /api/groups", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		groups, err := a.Groups(r.Context(), u)
		if err != nil {
			internalError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, mapSlice(groups, newGroupResponse))
	})

	mux.HandleFunc("POST /api/groups", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		var req groupRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		g, err := a.CreateGroup(r.Context(), u, req.Name)
		if err != nil {
			groupError(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, newGroupResponse(g))
	})

	mux.HandleFunc("GET /api/groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndGroupID(w, r, a)
		if !ok {
			return
		}
		g, err := a.Group(r.Context(), u, id)
		if err != nil {
			groupError(w, r, err)
			return
		}
		members, err := a.Members(r.Context(), u, id)
		if err != nil {
			groupError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, groupDetailsResponse{
			groupResponse: newGroupResponse(g),
			MemberList:    mapSlice(members, newMemberResponse),
		})
	})

	mux.HandleFunc("PATCH /api/groups/{id}", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndGroupID(w, r, a)
		if !ok {
			return
		}
		var req groupRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		if err := a.RenameGroup(r.Context(), u, id, req.Name); err != nil {
			groupError(w, r, err)
			return
		}
		g, err := a.Group(r.Context(), u, id)
		if err != nil {
			groupError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, newGroupResponse(g))
	})

	mux.HandleFunc("POST /api/groups/{id}/leave", func(w http.ResponseWriter, r *http.Request) {
		u, id, ok := userAndGroupID(w, r, a)
		if !ok {
			return
		}
		if err := a.LeaveGroup(r.Context(), u, id); err != nil {
			groupError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// userAndGroupID returns the signed-in User and the Group id in the path.
// When either is missing it writes the error response and returns false.
func userAndGroupID(w http.ResponseWriter, r *http.Request, a *app.App) (app.User, int64, bool) {
	u, ok := currentUser(w, r, a)
	if !ok {
		return app.User{}, 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "no such group")
		return app.User{}, 0, false
	}
	return u, id, true
}

// groupError answers for an error from the Group part of the App API.
func groupError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrNoGroup):
		writeError(w, http.StatusNotFound, "no such group")
	case errors.Is(err, app.ErrInvalidGroupName):
		writeError(w, http.StatusBadRequest, "a group name has 1 to 40 characters")
	default:
		internalError(w, r, err)
	}
}

func newGroupResponse(g app.Group) groupResponse {
	return groupResponse{ID: g.ID, Name: g.Name, Members: g.Members}
}

func newMemberResponse(m app.Member) memberResponse {
	return memberResponse{Username: m.Username, JoinedAt: m.JoinedAt}
}
