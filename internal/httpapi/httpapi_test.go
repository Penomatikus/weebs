package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/httpapi"
	"github.com/Penomatikus/weebs/internal/testdb"
)

var frontend = fstest.MapFS{
	"index.html":          {Data: []byte("<html>weebs</html>")},
	"_app/immutable/a.js": {Data: []byte("console.log('a')")},
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _ := newServerWithApp(t)
	return srv
}

// newServerWithApp also returns the App behind the server, for setting up
// what the HTTP API can't, such as Users.
func newServerWithApp(t *testing.T) (*httptest.Server, *app.App) {
	t.Helper()
	a := app.New(app.Deps{
		DB:        testdb.New(t),
		Clock:     clock.NewFake(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)),
		Primary:   catalogtest.NewKitsu(),
		Secondary: catalogtest.NewTMDB(),
	})
	srv := httptest.NewServer(httpapi.New(a, frontend))
	t.Cleanup(srv.Close)
	return srv, a
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, strings.TrimSpace(string(body))
}

func TestHealthReportsOKWhenDatabaseIsReachable(t *testing.T) {
	srv := newServer(t)

	status, body := get(t, srv.URL+"/api/health")

	if status != http.StatusOK || body != `{"status":"ok"}` {
		t.Fatalf("got %d %s", status, body)
	}
}

func TestUnknownAPIPathIsJSONNotFound(t *testing.T) {
	srv := newServer(t)

	status, body := get(t, srv.URL+"/api/nope")

	if status != http.StatusNotFound || body != `{"error":"not found"}` {
		t.Fatalf("got %d %s", status, body)
	}
}

func TestFrontendServesFilesAndFallsBackToIndex(t *testing.T) {
	srv := newServer(t)

	tests := []struct {
		path, want string
	}{
		{"/", "<html>weebs</html>"},
		{"/groups/42", "<html>weebs</html>"},
		{"/_app/immutable/a.js", "console.log('a')"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			status, body := get(t, srv.URL+tt.path)
			if status != http.StatusOK || body != tt.want {
				t.Fatalf("got %d %q", status, body)
			}
		})
	}
}
