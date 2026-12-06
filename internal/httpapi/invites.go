package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
)

// inviteRequest is the body of POST /api/invites.
type inviteRequest struct {
	// GroupID is the Group the link joins; absent or 0 for a sign-up link.
	GroupID int64 `json:"groupId"`
}

// inviteResponse is the body of POST /api/invites.
type inviteResponse struct {
	Token     string    `json:"token"`
	GroupID   int64     `json:"groupId,omitempty"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// inviteDetailsResponse is the body of GET /api/invites/{token}.
type inviteDetailsResponse struct {
	InvitedBy string    `json:"invitedBy"`
	GroupID   int64     `json:"groupId,omitempty"`
	GroupName string    `json:"groupName,omitempty"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// acceptResponse is the body of POST /api/invites/{token}/accept.
type acceptResponse struct {
	GroupID int64 `json:"groupId"`
}

// signUpRequest is the body of POST /api/invites/{token}/signup.
type signUpRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// routeInvites registers the Invite Link endpoints. Reading a link and
// signing up with it work signed out; creating and accepting one need a
// signed-in User.
func routeInvites(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("POST /api/invites", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		var req inviteRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		inv, err := a.CreateInvite(r.Context(), u, req.GroupID)
		if err != nil {
			groupError(w, r, err)
			return
		}
		writeJSON(w, http.StatusCreated, inviteResponse{Token: inv.Token, GroupID: inv.GroupID, ExpiresAt: inv.ExpiresAt})
	})

	mux.HandleFunc("GET /api/invites/{token}", func(w http.ResponseWriter, r *http.Request) {
		d, err := a.InviteDetails(r.Context(), r.PathValue("token"))
		if err != nil {
			inviteError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, inviteDetailsResponse{
			InvitedBy: d.InvitedBy, GroupID: d.GroupID, GroupName: d.GroupName, ExpiresAt: d.ExpiresAt,
		})
	})

	mux.HandleFunc("POST /api/invites/{token}/accept", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if !ok {
			return
		}
		groupID, err := a.AcceptInvite(r.Context(), u, r.PathValue("token"))
		if err != nil {
			inviteError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, acceptResponse{GroupID: groupID})
	})

	mux.HandleFunc("POST /api/invites/{token}/signup", func(w http.ResponseWriter, r *http.Request) {
		var req signUpRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		s, err := a.SignUp(r.Context(), r.PathValue("token"), req.Username, req.Email, req.Password)
		if err != nil {
			inviteError(w, r, err)
			return
		}
		setSessionCookie(w, r, s.Token, s.ExpiresAt)
		writeJSON(w, http.StatusCreated, userResponse{Username: s.User.Username})
	})
}

// inviteError answers for an error from the Invite Link part of the App API.
func inviteError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrInvalidInvite):
		writeError(w, http.StatusNotFound, "invalid invite link")
	case errors.Is(err, app.ErrNotAGroupInvite):
		writeError(w, http.StatusConflict, "invite link is not for a group")
	case errors.Is(err, app.ErrAlreadyMember):
		writeError(w, http.StatusConflict, "already a member")
	case errors.Is(err, app.ErrInvalidUsername):
		writeError(w, http.StatusBadRequest, "invalid username")
	case errors.Is(err, app.ErrInvalidEmail):
		writeError(w, http.StatusBadRequest, "invalid email address")
	case errors.Is(err, app.ErrInvalidPassword):
		writeError(w, http.StatusBadRequest, "password too short")
	case errors.Is(err, app.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username is taken")
	case errors.Is(err, app.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email address already has an account")
	default:
		internalError(w, r, err)
	}
}
