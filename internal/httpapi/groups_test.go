package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

// signIn returns a browser signed in as a new User name on the server at
// base, created through a.
func signIn(t *testing.T, base string, create func(name string), name string) *browser {
	t.Helper()
	create(name)
	b := newBrowser(t, base)
	b.expect("POST", "/api/session", fmt.Sprintf(`{"login":%q,"password":"a-long-password"}`, name), http.StatusOK, fmt.Sprintf(`{"username":%q}`, name))
	return b
}

func TestGroupsAndInvites(t *testing.T) {
	srv, a := newServerWithApp(t)
	create := func(name string) {
		if _, err := a.CreateUser(context.Background(), name, name+"@example.com", "a-long-password"); err != nil {
			t.Fatal(err)
		}
	}
	frieren := signIn(t, srv.URL, create, "Frieren")
	stark := signIn(t, srv.URL, create, "Stark")
	fern := newBrowser(t, srv.URL) // no account yet

	frieren.expect("GET", "/api/groups", "", http.StatusOK, `[]`)
	frieren.expect("POST", "/api/groups", `{"name":""}`, http.StatusBadRequest, `{"error":"a group name has 1 to 40 characters"}`)
	status, body := frieren.do("POST", "/api/groups", `{"name":"Heldentruppe"}`)
	group := decode[struct {
		ID int64 `json:"id"`
	}](t, body)
	if status != http.StatusCreated || group.ID == 0 {
		t.Fatalf("create group: %d %s", status, body)
	}
	path := fmt.Sprintf("/api/groups/%d", group.ID)
	frieren.expect("PATCH", path, `{"name":"Himmels Truppe"}`, http.StatusOK, fmt.Sprintf(`{"id":%d,"name":"Himmels Truppe","members":1}`, group.ID))

	// Outsiders can't tell the Group exists.
	stark.expect("GET", path, "", http.StatusNotFound, `{"error":"no such group"}`)
	stark.expect("POST", "/api/invites", fmt.Sprintf(`{"groupId":%d}`, group.ID), http.StatusNotFound, `{"error":"no such group"}`)

	// Frieren invites Fern, who signs up through the link.
	status, body = frieren.do("POST", "/api/invites", fmt.Sprintf(`{"groupId":%d}`, group.ID))
	invite := decode[struct {
		Token string `json:"token"`
	}](t, body)
	if status != http.StatusCreated || invite.Token == "" {
		t.Fatalf("create invite: %d %s", status, body)
	}
	invitePath := "/api/invites/" + invite.Token
	status, body = fern.do("GET", invitePath, "")
	details := decode[struct {
		InvitedBy string `json:"invitedBy"`
		GroupName string `json:"groupName"`
	}](t, body)
	if status != http.StatusOK || details.InvitedBy != "Frieren" || details.GroupName != "Himmels Truppe" {
		t.Fatalf("invite details: %d %s", status, body)
	}
	fern.expect("POST", invitePath+"/signup", `{"username":"Fern","email":"fern@example.com","password":"short"}`, http.StatusBadRequest, `{"error":"password too short"}`)
	fern.expect("POST", invitePath+"/signup", `{"username":"Fern","email":"fern@example.com","password":"zoltraak-123"}`, http.StatusCreated, `{"username":"Fern"}`)
	fern.expect("GET", "/api/me", "", http.StatusOK, `{"username":"Fern"}`)
	fern.expect("GET", "/api/groups", "", http.StatusOK, fmt.Sprintf(`[{"id":%d,"name":"Himmels Truppe","members":2}]`, group.ID))

	// The link is used up.
	stark.expect("POST", invitePath+"/accept", "", http.StatusNotFound, `{"error":"invalid invite link"}`)

	status, body = frieren.do("GET", path, "")
	members := decode[struct {
		MemberList []struct {
			Username string `json:"username"`
		} `json:"memberList"`
	}](t, body)
	if status != http.StatusOK || len(members.MemberList) != 2 {
		t.Fatalf("group details: %d %s", status, body)
	}

	// Fern leaves; then Frieren, the last Member, and the Group is gone.
	fern.expect("POST", path+"/leave", "", http.StatusNoContent, ``)
	fern.expect("GET", "/api/groups", "", http.StatusOK, `[]`)
	frieren.expect("POST", path+"/leave", "", http.StatusNoContent, ``)
	frieren.expect("GET", path, "", http.StatusNotFound, `{"error":"no such group"}`)
}

func TestGroupEndpointsNeedSignIn(t *testing.T) {
	b := newBrowser(t, newServer(t).URL)

	b.expect("GET", "/api/groups", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/groups", `{"name":"Heldentruppe"}`, http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/invites", `{}`, http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/invites/x/accept", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/invites/x", "", http.StatusNotFound, `{"error":"invalid invite link"}`)
}
