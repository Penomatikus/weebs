package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
)

func newInvite(t *testing.T, a *app.App, u app.User, groupID int64) app.Invite {
	t.Helper()
	inv, err := a.CreateInvite(context.Background(), u, groupID)
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func TestGroupInviteJoinsTheGroupOnce(t *testing.T) {
	a, clk := newApp(t)
	frieren, fern, stark := newUser(t, a, "Frieren"), newUser(t, a, "Fern"), newUser(t, a, "Stark")
	g := newGroup(t, a, frieren, "Heldentruppe")
	inv := newInvite(t, a, frieren, g.ID)
	ctx := context.Background()

	d, err := a.InviteDetails(ctx, inv.Token)
	if err != nil || d.InvitedBy != "Frieren" || d.GroupID != g.ID || d.GroupName != "Heldentruppe" {
		t.Fatalf("details = %+v, %v", d, err)
	}
	clk.Advance(time.Minute)
	if id, err := a.AcceptInvite(ctx, fern, inv.Token); err != nil || id != g.ID {
		t.Fatalf("AcceptInvite = %d, %v", id, err)
	}
	if members, _ := a.Members(ctx, fern, g.ID); len(members) != 2 || members[1].Username != "Fern" {
		t.Errorf("members = %+v, want Frieren and Fern", members)
	}
	// Single use.
	if _, err := a.AcceptInvite(ctx, stark, inv.Token); !errors.Is(err, app.ErrInvalidInvite) {
		t.Errorf("second use: err = %v, want ErrInvalidInvite", err)
	}
	if _, err := a.InviteDetails(ctx, inv.Token); !errors.Is(err, app.ErrInvalidInvite) {
		t.Errorf("details after use: err = %v, want ErrInvalidInvite", err)
	}
}

func TestInviteRules(t *testing.T) {
	a, clk := newApp(t)
	frieren, fern := newUser(t, a, "Frieren"), newUser(t, a, "Fern")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()

	// Only Members invite to a Group.
	if _, err := a.CreateInvite(ctx, fern, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("outsider inviting: err = %v, want ErrNoGroup", err)
	}
	// A Member accepting stays a Member, and the link stays unused.
	inv := newInvite(t, a, frieren, g.ID)
	if _, err := a.AcceptInvite(ctx, frieren, inv.Token); !errors.Is(err, app.ErrAlreadyMember) {
		t.Errorf("member accepting: err = %v, want ErrAlreadyMember", err)
	}
	// A sign-up link has nothing to join for someone with an account.
	signUpOnly := newInvite(t, a, frieren, 0)
	if _, err := a.AcceptInvite(ctx, fern, signUpOnly.Token); !errors.Is(err, app.ErrNotAGroupInvite) {
		t.Errorf("accepting a sign-up link: err = %v, want ErrNotAGroupInvite", err)
	}
	// Links expire after a week.
	clk.Advance(app.InviteLifetime)
	if _, err := a.AcceptInvite(ctx, fern, inv.Token); !errors.Is(err, app.ErrInvalidInvite) {
		t.Errorf("expired: err = %v, want ErrInvalidInvite", err)
	}
	if _, err := a.AcceptInvite(ctx, fern, "no-such-token"); !errors.Is(err, app.ErrInvalidInvite) {
		t.Errorf("unknown: err = %v, want ErrInvalidInvite", err)
	}
}

func TestLeavingAndRejoiningKeepsTheMembership(t *testing.T) {
	a, clk := newApp(t)
	frieren, fern := newUser(t, a, "Frieren"), newUser(t, a, "Fern")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()
	if _, err := a.AcceptInvite(ctx, fern, newInvite(t, a, frieren, g.ID).Token); err != nil {
		t.Fatal(err)
	}
	joined, _ := a.Members(ctx, fern, g.ID)

	if err := a.LeaveGroup(ctx, fern, g.ID); err != nil {
		t.Fatal(err)
	}
	if members, _ := a.Members(ctx, frieren, g.ID); len(members) != 1 {
		t.Errorf("members after Fern left = %+v, want only Frieren", members)
	}
	clk.Advance(time.Hour)
	if _, err := a.AcceptInvite(ctx, fern, newInvite(t, a, frieren, g.ID).Token); err != nil {
		t.Fatal(err)
	}
	members, _ := a.Members(ctx, frieren, g.ID)
	if len(members) != 2 || !members[1].JoinedAt.Equal(joined[1].JoinedAt) {
		t.Errorf("members after rejoining = %+v, want Fern back with her first join date %v", members, joined[1].JoinedAt)
	}
}

func TestSignUpThroughAGroupInvite(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")
	inv := newInvite(t, a, frieren, g.ID)
	ctx := context.Background()

	s, err := a.SignUp(ctx, inv.Token, "Fern", " fern@example.com ", "zoltraak-123")
	if err != nil {
		t.Fatal(err)
	}
	if s.User.Username != "Fern" {
		t.Errorf("signed in as %q", s.User.Username)
	}
	if u, err := a.CurrentUser(ctx, s.Token); err != nil || u.Username != "Fern" {
		t.Errorf("session user = %+v, %v", u, err)
	}
	if _, err := a.Group(ctx, s.User, g.ID); err != nil {
		t.Errorf("Fern is no Member: %v", err)
	}
	if _, err := a.SignIn(ctx, "fern@example.com", "zoltraak-123"); err != nil {
		t.Errorf("signing in with the trimmed email: %v", err)
	}
	if _, err := a.SignUp(ctx, inv.Token, "Stark", "stark@example.com", "eisen-und-stahl"); !errors.Is(err, app.ErrInvalidInvite) {
		t.Errorf("reusing the link: err = %v, want ErrInvalidInvite", err)
	}
}

func TestSignUpRules(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")
	inv := newInvite(t, a, frieren, 0)
	ctx := context.Background()

	for _, tt := range []struct {
		username, email, password string
		want                      error
	}{
		{"Fe", "fern@example.com", "zoltraak-123", app.ErrInvalidUsername},
		{"Fern Schülerin", "fern@example.com", "zoltraak-123", app.ErrInvalidUsername},
		{"a_name_that_is_far_too_long", "fern@example.com", "zoltraak-123", app.ErrInvalidUsername},
		{"Fern", "fern-at-example.com", "zoltraak-123", app.ErrInvalidEmail},
		{"Fern", "fern@localhost", "zoltraak-123", app.ErrInvalidEmail},
		{"Fern", "fern@example.com", "short", app.ErrInvalidPassword},
		{"frieren", "fern@example.com", "zoltraak-123", app.ErrUsernameTaken},
		{"Fern", "FRIEREN@example.com", "zoltraak-123", app.ErrEmailTaken},
	} {
		if _, err := a.SignUp(ctx, inv.Token, tt.username, tt.email, tt.password); !errors.Is(err, tt.want) {
			t.Errorf("SignUp(%q, %q): err = %v, want %v", tt.username, tt.email, err, tt.want)
		}
	}
	// None of the refused attempts used the link up.
	if _, err := a.SignUp(ctx, inv.Token, "Fern_2", "fern@example.com", "zoltraak-123"); err != nil {
		t.Errorf("valid sign-up after refusals: %v", err)
	}
}
