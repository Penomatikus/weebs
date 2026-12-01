// Command recordkitsu records what the Kitsu adapter fetches for one entry as
// a test fixture (see internal/catalogue/catalogtest):
//
//	go run ./tools/recordkitsu -id 48269 -o internal/catalogue/catalogtest/fixtures/dandadan.json
//
// It calls the real Kitsu API, so recordings capture Kitsu as it is today.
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
	"github.com/Penomatikus/weebs/internal/catalogue/kitsu"
)

// fixture is the file format catalogtest reads.
type fixture struct {
	// Recorded is the date of the recording, as YYYY-MM-DD.
	Recorded string `json:"recorded"`
	// Entries is what kitsu.Client.FetchGraph returned.
	Entries []catalogue.Entry `json:"entries"`
}

func main() {
	id := flag.String("id", "", "Kitsu anime id to record")
	out := flag.String("o", "", "output file")
	flag.Parse()
	if *id == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*id, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(id, out string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	client := kitsu.New(&http.Client{Timeout: 30 * time.Second}, kitsu.DefaultBaseURL)
	entries, err := client.FetchGraph(ctx, id)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(fixture{
		Recorded: time.Now().UTC().Format(time.DateOnly),
		Entries:  entries,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("recorded %d entries for %s into %s\n", len(entries), id, out)
	return nil
}
