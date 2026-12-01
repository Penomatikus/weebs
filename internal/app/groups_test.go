package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Penomatikus/weebs/internal/app"
)

// newUser creates a User called name.
func newUser(t *testing.T, a *app.App, name string) app.User {
	t.Helper()
	u, err := a.CreateUser(context.Background(), name, strings.ToLower(name)+"@example.com", "a-long-password")
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func newGroup(t *testing.T, a *app.App, u app.User, name string) app.Group {
	t.Helper()
	g, err := a.CreateGroup(context.Background(), u, name)
	if err != nil {
		t.Fatalf("CreateGroup(%q): %v", name, err)
	}
	return g
}

func groupNames(t *testing.T, a *app.App, u app.User) []string {
	t.Helper()
	groups, err := a.Groups(context.Background(), u)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, g := range groups {
		names = append(names, g.Name)
	}
	return names
}

func TestCreateGroupMakesItsCreatorAMember(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")

	g := newGroup(t, a, frieren, "  Heldentruppe  ")

	if g.Name != "Heldentruppe" || g.Members != 1 {
		t.Errorf("group = %+v, want the trimmed name and one Member", g)
	}
	members, err := a.Members(context.Background(), frieren, g.ID)
	if err != nil || len(members) != 1 || members[0].Username != "Frieren" {
		t.Errorf("members = %+v, %v; want Frieren", members, err)
	}
	if got := groupNames(t, a, frieren); len(got) != 1 || got[0] != "Heldentruppe" {
		t.Errorf("Frieren's groups = %q", got)
	}
}

func TestGroupNamesMustBeValid(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")

	for _, name := range []string{"", "   ", strings.Repeat("x", 41), "Tab\there"} {
		if _, err := a.CreateGroup(context.Background(), frieren, name); !errors.Is(err, app.ErrInvalidGroupName) {
			t.Errorf("CreateGroup(%q): err = %v, want ErrInvalidGroupName", name, err)
		}
		if err := a.RenameGroup(context.Background(), frieren, g.ID, name); !errors.Is(err, app.ErrInvalidGroupName) {
			t.Errorf("RenameGroup(%q): err = %v, want ErrInvalidGroupName", name, err)
		}
	}
	if _, err := a.CreateGroup(context.Background(), frieren, strings.Repeat("ä", 40)); err != nil {
		t.Errorf("40 characters: %v", err)
	}
}

func TestGroupsAreOnlyForTheirMembers(t *testing.T) {
	a, _ := newApp(t)
	frieren, stark := newUser(t, a, "Frieren"), newUser(t, a, "Stark")
	g := newGroup(t, a, frieren, "Heldentruppe")
	ctx := context.Background()

	if _, err := a.Group(ctx, stark, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("Group as an outsider: err = %v, want ErrNoGroup", err)
	}
	if _, err := a.Members(ctx, stark, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("Members as an outsider: err = %v, want ErrNoGroup", err)
	}
	if err := a.RenameGroup(ctx, stark, g.ID, "Übernommen"); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("RenameGroup as an outsider: err = %v, want ErrNoGroup", err)
	}
	if err := a.LeaveGroup(ctx, stark, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("LeaveGroup as an outsider: err = %v, want ErrNoGroup", err)
	}
	if got := groupNames(t, a, stark); len(got) != 0 {
		t.Errorf("Stark's groups = %q, want none", got)
	}
}

func TestAnyMemberCanRenameAGroup(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")

	if err := a.RenameGroup(context.Background(), frieren, g.ID, "Himmels Truppe"); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.Group(context.Background(), frieren, g.ID); got.Name != "Himmels Truppe" {
		t.Errorf("name = %q", got.Name)
	}
}

func TestLeavingTheLastMemberDeletesTheGroup(t *testing.T) {
	a, _ := newApp(t)
	frieren := newUser(t, a, "Frieren")
	g := newGroup(t, a, frieren, "Heldentruppe")

	if err := a.LeaveGroup(context.Background(), frieren, g.ID); err != nil {
		t.Fatal(err)
	}
	if got := groupNames(t, a, frieren); len(got) != 0 {
		t.Errorf("groups after leaving = %q, want none", got)
	}
	if _, err := a.Group(context.Background(), frieren, g.ID); !errors.Is(err, app.ErrNoGroup) {
		t.Errorf("err = %v, want ErrNoGroup", err)
	}
}
