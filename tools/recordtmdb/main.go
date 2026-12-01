// Command recordtmdb records the TV show (with its seasons) or movie (with its
// runtime) the TMDB adapter finds for a Title as a test fixture (see
// internal/catalogue/catalogtest):
//
//	make record-tmdb QUERY="Sousou no Frieren" DATE=2023-09-29 OUT=internal/catalogue/catalogtest/fixtures/frieren.tmdb.json
//	make record-tmdb QUERY="Kimetsu no Yaiba: Mugen Ressha-hen" DATE=2020-10-16 MOVIE=1 OUT=internal/catalogue/catalogtest/fixtures/mugen-train.tmdb-movie.json
//
// QUERY and DATE are the Title's original (Kitsu) name and its first Season's
// start or the Movie's release date, as the Title Builder reports them. It
// calls the real TMDB API with the token in WEEBS_TMDB_TOKEN, so recordings
// capture TMDB as it is today.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/tmdb"
)

// fixture is the file format catalogtest reads.
type fixture struct {
	// Recorded is the date of the recording, as YYYY-MM-DD.
	Recorded string `json:"recorded"`
	// Show is what tmdb.Client.FindShow or FindMovie returned, with the
	// seasons FetchSeasons returned for a TV show or the runtime
	// FetchRuntime returned for a movie.
	Show catalogue.Show `json:"show"`
}

func main() {
	query := flag.String("query", "", "the Title's Kitsu name")
	date := flag.String("date", "", "the Title's first Season's start date, YYYY-MM-DD")
	out := flag.String("o", "", "output file")
	movie := flag.Bool("movie", false, "look for a movie instead of a TV show")
	flag.Parse()
	if *query == "" || *date == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	token := os.Getenv("WEEBS_TMDB_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "WEEBS_TMDB_TOKEN is not set")
		os.Exit(2)
	}
	if err := run(token, *query, *date, *movie, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(token, query, date string, movie bool, out string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := tmdb.New(&http.Client{Timeout: 30 * time.Second}, tmdb.DefaultBaseURL, token)
	show, err := find(ctx, client, query, date, movie)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(fixture{
		Recorded: time.Now().UTC().Format(time.DateOnly),
		Show:     show,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("recorded TMDB show %d (%s) with %d seasons, %d episodes, runtime %d into %s\n",
		show.ID, show.Name, len(show.Seasons), len(show.Episodes()), show.Runtime, out)
	return nil
}

// find looks up the movie with its runtime, or the TV show with its seasons.
func find(ctx context.Context, client *tmdb.Client, query, date string, movie bool) (catalogue.Show, error) {
	if movie {
		show, err := client.FindMovie(ctx, query, date)
		if err != nil {
			return show, err
		}
		show.Runtime, err = client.FetchRuntime(ctx, show.ID)
		return show, err
	}
	show, err := client.FindShow(ctx, query, date)
	if err != nil {
		return show, err
	}
	show.Seasons, err = client.FetchSeasons(ctx, show.ID)
	return show, err
}
