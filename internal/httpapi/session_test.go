package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
)

// browser is an HTTP client that keeps cookies, like a browser tab.
type browser struct {
	t      *testing.T
	client *http.Client
	base   string
}

func newBrowser(t *testing.T, base string) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{t: t, client: &http.Client{Jar: jar}, base: base}
}

// do sends a request with an optional JSON body and returns the status and
// trimmed body.
func (b *browser) do(method, path, jsonBody string) (int, string) {
	b.t.Helper()
	req, err := http.NewRequest(method, b.base+path, strings.NewReader(jsonBody))
	if err != nil {
		b.t.Fatal(err)
	}
	if jsonBody != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return res.StatusCode, strings.TrimSpace(string(body))
}

func (b *browser) expect(method, path, jsonBody string, wantStatus int, wantBody string) {
	b.t.Helper()
	if status, body := b.do(method, path, jsonBody); status != wantStatus || body != wantBody {
		b.t.Fatalf("%s %s = %d %s, want %d %s", method, path, status, body, wantStatus, wantBody)
	}
}

func TestSignInAndOut(t *testing.T) {
	srv, a := newServerWithApp(t)
	if _, err := a.CreateUser(context.Background(), "Frieren", "frieren@example.com", "zoltraak-123"); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, srv.URL)

	b.expect("GET", "/api/me", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
	b.expect("POST", "/api/session", `{"login":"frieren","password":"zoltraak-123"}`, http.StatusOK, `{"username":"Frieren"}`)
	b.expect("GET", "/api/me", "", http.StatusOK, `{"username":"Frieren"}`)
	b.expect("DELETE", "/api/session", "", http.StatusNoContent, "")
	b.expect("GET", "/api/me", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
}

func TestSignInRejectsWrongPassword(t *testing.T) {
	srv, a := newServerWithApp(t)
	if _, err := a.CreateUser(context.Background(), "Frieren", "frieren@example.com", "zoltraak-123"); err != nil {
		t.Fatal(err)
	}
	b := newBrowser(t, srv.URL)

	b.expect("POST", "/api/session", `{"login":"Frieren","password":"nope"}`, http.StatusUnauthorized, `{"error":"wrong username, email or password"}`)
	b.expect("GET", "/api/me", "", http.StatusUnauthorized, `{"error":"not signed in"}`)
}

func TestSignInOnlyAcceptsJSON(t *testing.T) {
	srv := newServer(t)

	// A cross-site HTML form can only send form encodings, never JSON.
	res, err := http.Post(srv.URL+"/api/session", "application/x-www-form-urlencoded", strings.NewReader("login=a&password=b"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("form post status = %d, want 415", res.StatusCode)
	}
}
