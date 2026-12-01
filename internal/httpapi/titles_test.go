package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// signedInBrowser returns a browser signed in as a fresh User.
func signedInBrowser(t *testing.T) *browser {
	t.Helper()
	srv, a := newServerWithApp(t)
	if _, err := a.CreateUser(context.Background(), "Frieren", "frieren@example.com", "zoltraak-123"); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, srv.URL)
	b.expect("POST", "/api/session", `{"login":"Frieren","password":"zoltraak-123"}`, http.StatusOK, `{"username":"Frieren"}`)
	return b
}

func decode[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return v
}

func TestGetMovie(t *testing.T) {
	b := signedInBrowser(t)

	status, body := b.do("GET", "/api/titles/42586", "")

	got := decode[struct {
		Movie   bool   `json:"movie"`
		Summary string `json:"summary"`
		Runtime int    `json:"runtime"`
	}](t, body)
	if status != http.StatusOK || !got.Movie || got.Summary == "" || got.Runtime != 117 {
		t.Fatalf("got %d %s", status, body)
	}
}

func TestGetTitleOnlyInSecondaryCatalogue(t *testing.T) {
	b := signedInBrowser(t)

	status, body := b.do("GET", "/api/titles/tmdb-tv-314271", "")

	got := decode[struct {
		ID                   string     `json:"id"`
		Name                 string     `json:"name"`
		StreamingByJustWatch bool       `json:"streamingByJustWatch"`
		Seasons              []struct{} `json:"seasons"`
	}](t, body)
	if status != http.StatusOK || got.ID != "tmdb-tv-314271" || got.Name != "Bass X Machina" || !got.StreamingByJustWatch || len(got.Seasons) != 1 {
		t.Fatalf("got %d %s", status, body)
	}
}

func TestTitlesNeedSignIn(t *testing.T) {
	b := newBrowser(t, newServer(t).URL)

	b.expect("GET", "/api/titles?q=dandadan", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/titles/48269", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/showcase", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("GET", "/api/recent", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/recent", `{"id":"46474","name":"Frieren"}`, http.StatusUnauthorized, `{"error":"not signed in"}`)
}

func TestRecentTitles(t *testing.T) {
	b := signedInBrowser(t)
	b.expect("GET", "/api/recent", "", http.StatusOK, `[]`)

	// Loading a Title, e.g. to preload its page, doesn't count as opening it.
	if status, body := b.do("GET", "/api/titles/46474", ""); status != http.StatusOK {
		t.Fatalf("GET title: %d %s", status, body)
	}
	b.expect("GET", "/api/recent", "", http.StatusOK, `[]`)

	frieren := `{"id":"46474","name":"Frieren - Nach dem Ende der Reise","coverUrl":"https://media.kitsu.app/x.jpg","movie":false,"seasons":3}`
	b.expect("POST", "/api/recent", frieren, http.StatusNoContent, ``)
	b.expect("GET", "/api/recent", "", http.StatusOK, `[`+frieren+`]`)
	b.expect("POST", "/api/recent", `{"id":"","name":"Nameless"}`, http.StatusBadRequest, `{"error":"invalid Title"}`)
}

func TestShowcase(t *testing.T) {
	b := signedInBrowser(t)

	status, body := b.do("GET", "/api/showcase", "")

	got := decode[struct {
		Covers []string `json:"covers"`
	}](t, body)
	if status != http.StatusOK || len(got.Covers) != 6 {
		t.Fatalf("got %d %s, want the covers of the six fixtures", status, body)
	}
}

func TestSearchTitles(t *testing.T) {
	b := signedInBrowser(t)

	status, body := b.do("GET", "/api/titles?q=dandadan", "")

	type result struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Movie   bool   `json:"movie"`
		Seasons int    `json:"seasons"`
	}
	got := decode[struct {
		Results     []result `json:"results"`
		Suggestions []string `json:"suggestions"`
	}](t, body)
	if status != http.StatusOK || len(got.Results) != 1 || got.Results[0] != (result{ID: "48269", Name: "DAN DA DAN", Seasons: 3}) || got.Suggestions == nil {
		t.Fatalf("got %d %s", status, body)
	}
	b.expect("GET", "/api/titles?q=", "", http.StatusOK, `{"results":[],"suggestions":[]}`)
}

func TestGetTitle(t *testing.T) {
	b := signedInBrowser(t)

	status, body := b.do("GET", "/api/titles/49240", "")

	type episode struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		AirDate string `json:"airDate"`
	}
	got := decode[struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		OriginalName string `json:"originalName"`
		Seasons      []struct {
			ID             string    `json:"id"`
			Summary        string    `json:"summary"`
			EpisodeRuntime int       `json:"episodeRuntime"`
			Episodes       []episode `json:"episodes"`
		} `json:"seasons"`
		Related []struct{} `json:"related"`
	}](t, body)
	if status != http.StatusOK || got.ID != "46474" || got.Name != "Frieren - Nach dem Ende der Reise" ||
		got.OriginalName != "Sousou no Frieren" || len(got.Seasons) != 3 || got.Related == nil {
		t.Fatalf("got %d %s", status, body)
	}
	want := episode{Number: 1, Title: "Lasst uns aufbrechen", AirDate: "2026-01-16"}
	if ep := got.Seasons[1].Episodes[0]; ep != want {
		t.Errorf("Season 2 E1 = %+v, want %+v", ep, want)
	}
	if s1 := got.Seasons[0]; s1.Summary == "" || s1.EpisodeRuntime != 25 {
		t.Errorf("Season 1 summary %.40q, episode runtime %d; want TMDB's summary and 25", s1.Summary, s1.EpisodeRuntime)
	}
	if s3 := got.Seasons[2]; s3.Episodes == nil || len(s3.Episodes) != 0 {
		t.Errorf("announced Season 3 episodes = %v, want []", s3.Episodes)
	}
}

func TestGetUnknownTitle(t *testing.T) {
	b := signedInBrowser(t)

	b.expect("GET", "/api/titles/999999", "", http.StatusNotFound, `{"error":"no such Title"}`)
}
