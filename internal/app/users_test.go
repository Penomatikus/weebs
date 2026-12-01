package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/testdb"
)

func newApp(t *testing.T) (*app.App, *clock.Fake) {
	t.Helper()
	clk := clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	return app.New(app.Deps{DB: testdb.New(t), Clock: clk}), clk
}

func createUser(t *testing.T, a *app.App, username, email, password string) app.User {
	t.Helper()
	u, err := a.CreateUser(context.Background(), username, email, password)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func signIn(t *testing.T, a *app.App, login, password string) app.Session {
	t.Helper()
	s, err := a.SignIn(context.Background(), login, password)
	if err != nil {
		t.Fatalf("SignIn(%q): %v", login, err)
	}
	return s
}

func assertSignedInAs(t *testing.T, a *app.App, token, username string) {
	t.Helper()
	u, err := a.CurrentUser(context.Background(), token)
	if err != nil || u.Username != username {
		t.Fatalf("CurrentUser = %+v, %v; want %s", u, err, username)
	}
}

func assertSignedOut(t *testing.T, a *app.App, token string) {
	t.Helper()
	if _, err := a.CurrentUser(context.Background(), token); !errors.Is(err, app.ErrNotSignedIn) {
		t.Fatalf("CurrentUser err = %v, want ErrNotSignedIn", err)
	}
}

func TestSignInWithUsernameOrEmailIgnoringCase(t *testing.T) {
	a, _ := newApp(t)
	createUser(t, a, "Frieren", "frieren@example.com", "zoltraak-123")

	for _, login := range []string{"Frieren", "frieren", "frieren@example.com", "FRIEREN@Example.com"} {
		t.Run(login, func(t *testing.T) {
			s := signIn(t, a, login, "zoltraak-123")
			assertSignedInAs(t, a, s.Token, "Frieren")
		})
	}
}

func TestSignInRefusesWrongCredentials(t *testing.T) {
	a, _ := newApp(t)
	createUser(t, a, "Frieren", "frieren@example.com", "zoltraak-123")

	for _, tc := range []struct{ login, password string }{
		{"Frieren", "wrong-password"},
		{"Frieren", "ZOLTRAAK-123"},
		{"Himmel", "zoltraak-123"},
		{"", ""},
	} {
		if _, err := a.SignIn(context.Background(), tc.login, tc.password); !errors.Is(err, app.ErrWrongCredentials) {
			t.Errorf("SignIn(%q, %q) err = %v, want ErrWrongCredentials", tc.login, tc.password, err)
		}
	}
}

func TestSignOutOnlySignsOutThatDevice(t *testing.T) {
	a, _ := newApp(t)
	createUser(t, a, "Frieren", "frieren@example.com", "zoltraak-123")
	phone := signIn(t, a, "Frieren", "zoltraak-123")
	laptop := signIn(t, a, "Frieren", "zoltraak-123")

	if err := a.SignOut(context.Background(), phone.Token); err != nil {
		t.Fatal(err)
	}

	assertSignedOut(t, a, phone.Token)
	assertSignedInAs(t, a, laptop.Token, "Frieren")
}

func TestSignInExpires(t *testing.T) {
	a, clk := newApp(t)
	createUser(t, a, "Frieren", "frieren@example.com", "zoltraak-123")
	s := signIn(t, a, "Frieren", "zoltraak-123")

	clk.Advance(app.SessionLifetime - time.Second)
	assertSignedInAs(t, a, s.Token, "Frieren")

	clk.Advance(time.Second)
	assertSignedOut(t, a, s.Token)
}

func TestUnknownTokenIsNotSignedIn(t *testing.T) {
	a, _ := newApp(t)
	assertSignedOut(t, a, "made-up-token")
	assertSignedOut(t, a, "")
}

func TestUsernamesAndEmailsAreUniqueIgnoringCase(t *testing.T) {
	a, _ := newApp(t)
	createUser(t, a, "Frieren", "frieren@example.com", "zoltraak-123")

	if _, err := a.CreateUser(context.Background(), "FRIEREN", "other@example.com", "zoltraak-123"); !errors.Is(err, app.ErrUsernameTaken) {
		t.Errorf("same Username: err = %v, want ErrUsernameTaken", err)
	}
	if _, err := a.CreateUser(context.Background(), "Fern", "Frieren@Example.com", "zoltraak-123"); !errors.Is(err, app.ErrEmailTaken) {
		t.Errorf("same email: err = %v, want ErrEmailTaken", err)
	}
}
