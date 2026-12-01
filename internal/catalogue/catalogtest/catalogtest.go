// Package catalogtest holds Catalogue data recorded from the real Kitsu and
// TMDB APIs, and fake Catalogues that serve it, for tests.
//
// Fixtures are recorded with tools/recordkitsu (fixtures/<name>.json: what
// kitsu.Client.FetchGraph returned) and tools/recordtmdb
// (fixtures/<name>.tmdb.json: a TV show with its episodes, in German;
// fixtures/<name>.tmdb-movie.json: a movie).
package catalogtest

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

//go:embed fixtures/*.json
var fixtures embed.FS

// The kinds of fixture, told apart by how their file names end.
const (
	kitsuSuffix = ".json"
	showSuffix  = ".tmdb.json"
	movieSuffix = ".tmdb-movie.json"
)

// Entries returns the Kitsu entries recorded as fixture name, e.g.
// "dandadan". Each call returns a fresh copy the caller may change.
func Entries(t testing.TB, name string) []catalogue.Entry {
	t.Helper()
	entries, err := readEntries(name + kitsuSuffix)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

// Show returns the TMDB TV show recorded as fixture name, e.g. "dandadan",
// with its episodes. Each call returns a fresh copy the caller may change.
func Show(t testing.TB, name string) *catalogue.Show {
	t.Helper()
	show, err := readShow(name + showSuffix)
	if err != nil {
		t.Fatal(err)
	}
	return &show
}

// Movie returns the TMDB movie recorded as fixture name, e.g. "mugen-train".
func Movie(t testing.TB, name string) *catalogue.Show {
	t.Helper()
	movie, err := readShow(name + movieSuffix)
	if err != nil {
		t.Fatal(err)
	}
	return &movie
}

func readEntries(file string) ([]catalogue.Entry, error) {
	var f struct {
		Entries []catalogue.Entry `json:"entries"`
	}
	err := readFixture(file, &f)
	return f.Entries, err
}

func readShow(file string) (catalogue.Show, error) {
	var f struct {
		Show catalogue.Show `json:"show"`
	}
	err := readFixture(file, &f)
	return f.Show, err
}

func readFixture(file string, v any) error {
	data, err := fixtures.ReadFile(path.Join("fixtures", file))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("catalogtest: %s: %w", file, err)
	}
	return nil
}

// fixtureFiles returns the names of the fixture files of the kind that suffix
// ends, sorted.
func fixtureFiles(suffix string) []string {
	names, err := fs.Glob(fixtures, "fixtures/*.json")
	if err != nil {
		panic(err)
	}
	var out []string
	for _, n := range names {
		if kindOf(n) == suffix {
			out = append(out, path.Base(n))
		}
	}
	return out
}

// kindOf returns the suffix that tells which kind of fixture file name is.
func kindOf(name string) string {
	for _, suffix := range []string{movieSuffix, showSuffix} {
		if strings.HasSuffix(name, suffix) {
			return suffix
		}
	}
	return kitsuSuffix
}
