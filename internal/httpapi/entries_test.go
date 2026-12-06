package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestEntries(t *testing.T) {
	srv, a := newServerWithApp(t)
	create := func(name string) {
		if _, err := a.CreateUser(context.Background(), name, name+"@example.com", "a-long-password"); err != nil {
			t.Fatal(err)
		}
	}
	frieren := signIn(t, srv.URL, create, "Frieren")
	stark := signIn(t, srv.URL, create, "Stark")
	status, body := frieren.do("POST", "/api/groups", `{"name":"Heldentruppe"}`)
	group := decode[struct {
		ID int64 `json:"id"`
	}](t, body)
	if status != http.StatusCreated {
		t.Fatalf("create group: %d %s", status, body)
	}

	type summary struct {
		ID           int64  `json:"id"`
		GroupName    string `json:"groupName"`
		Name         string `json:"name"`
		Seasons      int    `json:"seasons"`
		Status       string `json:"status"`
		HiddenScores bool   `json:"hiddenScores"`
	}
	frieren.expect("POST", "/api/entries", fmt.Sprintf(`{"groupId":%d,"titleId":"46474"}`, group.ID), http.StatusBadRequest, `{"error":"nothing selected"}`)
	status, body = frieren.do("POST", "/api/entries", fmt.Sprintf(`{"groupId":%d,"titleId":"46474","seasons":["46474","49240"]}`, group.ID))
	added := decode[[]summary](t, body)
	if status != http.StatusCreated || len(added) != 1 || added[0].Seasons != 2 || added[0].GroupName != "Heldentruppe" || added[0].Status != "planning" || !added[0].HiddenScores {
		t.Fatalf("add: %d %s", status, body)
	}
	path := fmt.Sprintf("/api/entries/%d", added[0].ID)

	status, body = frieren.do("GET", fmt.Sprintf("/api/entries?group=%d", group.ID), "")
	if list := decode[[]summary](t, body); status != http.StatusOK || len(list) != 1 {
		t.Fatalf("group entries: %d %s", status, body)
	}
	frieren.expect("GET", "/api/entries", "", http.StatusOK, `[]`)
	status, body = frieren.do("GET", "/api/titles/49240/entries", "")
	if where := decode[[]summary](t, body); status != http.StatusOK || len(where) != 0 {
		// Season 2's id isn't the Title's; the Title page asks by the Title's id.
		t.Fatalf("entries by a Season's id: %d %s", status, body)
	}
	status, body = frieren.do("GET", "/api/titles/46474/entries", "")
	if where := decode[[]summary](t, body); status != http.StatusOK || len(where) != 1 {
		t.Fatalf("where the Title is: %d %s", status, body)
	}

	status, body = frieren.do("GET", path, "")
	detail := decode[struct {
		SeasonIDs []string `json:"seasonIds"`
		Title     struct {
			Name    string     `json:"name"`
			Seasons []struct{} `json:"seasons"`
		} `json:"title"`
	}](t, body)
	if status != http.StatusOK || len(detail.SeasonIDs) != 2 || len(detail.Title.Seasons) != 3 || detail.Title.Name != "Frieren - Nach dem Ende der Reise" {
		t.Fatalf("entry: %d %s", status, body)
	}

	// Outsiders see nothing.
	stark.expect("GET", path, "", http.StatusNotFound, `{"error":"no such entry"}`)
	stark.expect("PATCH", path, `{"status":"dropped"}`, http.StatusNotFound, `{"error":"no such entry"}`)

	// Hidden Scores can be switched in the request that leaves Planning.
	status, body = frieren.do("PATCH", path, `{"hiddenScores":false,"status":"watching"}`)
	if e := decode[summary](t, body); status != http.StatusOK || e.Status != "watching" || e.HiddenScores {
		t.Fatalf("change: %d %s", status, body)
	}
	frieren.expect("PATCH", path, `{"hiddenScores":true}`, http.StatusConflict, `{"error":"entry is not in planning"}`)
	frieren.expect("DELETE", path, "", http.StatusConflict, `{"error":"entry is not in planning"}`)
	frieren.expect("DELETE", path+"/seasons/49240", "", http.StatusNoContent, ``)
	frieren.expect("DELETE", path+"/seasons/46474", "", http.StatusConflict, `{"error":"entry's last season"}`)
	status, body = frieren.do("PATCH", path, `{"status":"planning"}`)
	if e := decode[summary](t, body); status != http.StatusOK || e.Status != "planning" || e.Seasons != 1 || e.HiddenScores {
		t.Fatalf("back to planning: %d %s", status, body)
	}
	frieren.expect("DELETE", path, "", http.StatusNoContent, ``)
	frieren.expect("GET", path, "", http.StatusNotFound, `{"error":"no such entry"}`)
}

func TestEntryEndpointsNeedSignIn(t *testing.T) {
	b := newBrowser(t, newServer(t).URL)

	b.expect("GET", "/api/entries", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/entries", `{"titleId":"46474","allSeasons":true}`, http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/entries/1", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/titles/46474/entries", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
}

func TestTitleEntriesIncludeRelatedTitlesAndSeasons(t *testing.T) {
	srv, a := newServerWithApp(t)
	frieren := signIn(t, srv.URL, func(name string) {
		if _, err := a.CreateUser(context.Background(), name, name+"@example.com", "a-long-password"); err != nil {
			t.Fatal(err)
		}
	}, "Frieren")
	status, body := frieren.do("POST", "/api/entries", `{"titleId":"41370","seasons":["41370"],"related":["42586"]}`)
	if status != http.StatusCreated {
		t.Fatalf("add: %d %s", status, body)
	}

	type where struct {
		TitleID   string   `json:"titleId"`
		SeasonIDs []string `json:"seasonIds"`
	}
	status, body = frieren.do("GET", "/api/titles/41370/entries", "")
	if got := decode[[]where](t, body); status != http.StatusOK || len(got) != 1 || len(got[0].SeasonIDs) != 1 || got[0].SeasonIDs[0] != "41370" {
		t.Fatalf("the Title alone: %d %s", status, body)
	}
	status, body = frieren.do("GET", "/api/titles/41370/entries?related=42586,48269", "")
	if got := decode[[]where](t, body); status != http.StatusOK || len(got) != 2 || got[1].TitleID != "42586" || got[1].SeasonIDs == nil || len(got[1].SeasonIDs) != 0 {
		t.Fatalf("with Related Titles: %d %s", status, body)
	}
}
