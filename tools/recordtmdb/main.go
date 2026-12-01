// Command recordtmdb records the show the TMDB adapter finds for a Title as a
// Title Builder test fixture:
//
//	make record-tmdb QUERY="Sousou no Frieren" DATE=2023-09-29 OUT=internal/titlebuilder/testdata/frieren.tmdb.json
//
// QUERY and DATE are the Title's Kitsu name and its first Season's start date,
// as the Title Builder reports them. It calls the real TMDB API with the
// token in WEEBS_TMDB_TOKEN, so recordings capture TMDB as it is today.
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

// fixture is the file format the Title Builder tests read.
type fixture struct {
	// Recorded is the date of the recording, as YYYY-MM-DD.
	Recorded string `json:"recorded"`
	// Show is what tmdb.Client.FindShow returned.
	Show catalogue.Show `json:"show"`
}

func main() {
	query := flag.String("query", "", "the Title's Kitsu name")
	date := flag.String("date", "", "the Title's first Season's start date, YYYY-MM-DD")
	out := flag.String("o", "", "output file")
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
	if err := run(token, *query, *date, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(token, query, date, out string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	client := tmdb.New(&http.Client{Timeout: 30 * time.Second}, tmdb.DefaultBaseURL, token)
	show, err := client.FindShow(ctx, query, date)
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
	fmt.Printf("recorded TMDB show %d (%s) with %d episodes into %s\n", show.ID, show.Name, len(show.Episodes), out)
	return nil
}
