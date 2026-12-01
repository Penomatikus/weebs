package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
)

// sessionCookie holds the session token of a signed-in browser. It is
// HttpOnly, so the frontend can't read it; it learns who is signed in from
// GET /api/me.
const sessionCookie = "weebs_session"

// maxBodyBytes caps the size of a JSON request body.
const maxBodyBytes = 1 << 20

// signInRequest is the body of POST /api/session.
type signInRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// userResponse is a User as the frontend sees them.
type userResponse struct {
	Username string `json:"username"`
}

// routeSessions registers sign-in, sign-out and GET /api/me.
func routeSessions(mux *http.ServeMux, a *app.App) {
	mux.HandleFunc("POST /api/session", func(w http.ResponseWriter, r *http.Request) {
		var req signInRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		s, err := a.SignIn(r.Context(), req.Login, req.Password)
		if errors.Is(err, app.ErrWrongCredentials) {
			writeError(w, http.StatusUnauthorized, "wrong username, email or password")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}
		setSessionCookie(w, r, s.Token, s.ExpiresAt)
		writeJSON(w, http.StatusOK, userResponse{Username: s.User.Username})
	})

	mux.HandleFunc("DELETE /api/session", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(sessionCookie); err == nil {
			if err := a.SignOut(r.Context(), c.Value); err != nil {
				internalError(w, r, err)
				return
			}
		}
		setSessionCookie(w, r, "", time.Unix(0, 0))
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/me", func(w http.ResponseWriter, r *http.Request) {
		u, ok := currentUser(w, r, a)
		if ok {
			writeJSON(w, http.StatusOK, userResponse{Username: u.Username})
		}
	})
}

// currentUser returns the User the request's session cookie belongs to. When
// there is none, it writes a 401 and returns false.
func currentUser(w http.ResponseWriter, r *http.Request, a *app.App) (app.User, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "not signed in")
		return app.User{}, false
	}
	u, err := a.CurrentUser(r.Context(), c.Value)
	if errors.Is(err, app.ErrNotSignedIn) {
		writeError(w, http.StatusUnauthorized, "not signed in")
		return app.User{}, false
	}
	if err != nil {
		internalError(w, r, err)
		return app.User{}, false
	}
	return u, true
}

// setSessionCookie sets the session cookie to token until expires; a past
// expiry deletes it. It is Secure behind HTTPS, which in production Caddy
// terminates, so plain-HTTP local development still works.
func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
	})
}

// decodeJSON decodes the request body into v. Only JSON bodies are accepted,
// which a cross-site HTML form can't send. On failure it writes the error
// response and returns false.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "expected application/json")
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// internalError logs err and answers with a 500 that doesn't leak it.
func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
