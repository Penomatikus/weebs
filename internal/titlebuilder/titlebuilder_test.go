package titlebuilder_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

// Fixtures are recorded from the real Kitsu API with tools/recordkitsu.
func load(t *testing.T, name string) []catalogue.Entry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Entries []catalogue.Entry `json:"entries"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f.Entries
}

// shape is the part of a Title the table compares: Seasons as "id:episodes"
// and Related Titles as "id" (single-Season Title) or "id:movie".
type shape struct {
	ID      string
	Name    string
	Movie   bool
	Seasons []string
	Related []string
}

func shapeOf(t titlebuilder.Title) shape {
	s := shape{ID: t.ID, Name: t.Name, Movie: t.Movie}
	for _, se := range t.Seasons {
		s.Seasons = append(s.Seasons, fmt.Sprintf("%s:%d", se.ID, len(se.Episodes)))
	}
	for _, r := range t.Related {
		id := r.ID
		if r.Movie {
			id += ":movie"
		}
		s.Related = append(s.Related, id)
	}
	return s
}

var (
	attackOnTitan = shape{
		ID: "7442", Name: "Attack on Titan",
		// Season 3 Part 2 and Final Season Part 2 are listed separately, so
		// they are Seasons of their own.
		Seasons: []string{"7442:25", "8671:12", "13569:12", "41982:10", "42422:16", "44240:12"},
		// The chain continues into two one-episode "Final Chapters" specials,
		// which are Movies. Junior High (an off-chain TV spinoff), recap
		// movies, recap ONAs, music videos, the PV and the Snickers advert
		// are left out.
		Related: []string{"7889", "7694", "8674", "42250:movie", "13718", "42247", "45959", "46038:movie", "47132:movie"},
	}
	demonSlayer = shape{
		ID: "41370", Name: "Kimetsu no Yaiba",
		// The chain runs through the Mugen Train movie; its 7-episode TV
		// recut (45249) is dropped. Kimetsu Gakuen (an off-chain ONA) and
		// recaps are left out; the unannounced Movie 2 has no date, so it
		// comes last.
		Seasons: []string{"41370:26", "44081:11", "45866:11", "47635:8"},
		Related: []string{"45828", "42586:movie", "49001:movie", "50005:movie"},
	}
)

func TestBuild(t *testing.T) {
	tests := []struct {
		name     string
		fixture  string
		selected string
		want     shape
	}{
		{"split seasons and specials on the chain", "attack-on-titan", "7442", attackOnTitan},
		{"selecting a later Season gives the same Title", "attack-on-titan", "13569", attackOnTitan},
		{"movie in the middle of the chain", "demon-slayer", "41370", demonSlayer},
		{"selecting the recut gives the same Title", "demon-slayer", "45249", demonSlayer},
		{"announced Season has no Episodes yet", "dandadan", "48269", shape{
			ID: "48269", Name: "Dandadan",
			Seasons: []string{"48269:12", "49425:12", "50163:0"},
		}},
		{"long runner stops at the last known Episode", "one-piece", "12", shape{
			ID: "12", Name: "One Piece",
			Seasons: []string{"12:1106"},
			Related: []string{
				"428:movie", "421:movie", "979:movie", "2162:movie", "422:movie",
				"2163:movie", "423:movie", "424:movie", "1113:movie", "1114:movie",
				"2260:movie", "425:movie", "426:movie", "1819:movie", "427:movie",
				"2443", "48887:movie", "4014:movie", "3492:movie", "5469:movie",
				"50719", "5987:movie", "6641:movie", "50721", "6827:movie",
				"7390:movie", "7402:movie", "7434", "48888:movie", "8718:movie",
				"11551:movie", "50720:movie", "11351:movie", "46584:movie", "42061:movie",
				"45513:movie", "49259:movie", "49504:movie", "50089:movie", "50922:movie",
				"50923:movie",
			},
		}},
		{"multi-episode OVA is a single-Season Title", "attack-on-titan-ova", "7694", shape{
			ID: "7694", Name: "Attack on Titan OVA",
			Seasons: []string{"7694:3"},
			Related: []string{"8674", "13718"},
		}},
		{"selected movie is a Movie", "demon-slayer", "42586", shape{
			ID: "42586", Name: "Kimetsu no Yaiba: Mugen Ressha-hen", Movie: true,
		}},
		{"selected one-episode special is a Movie", "attack-on-titan", "46038", shape{
			ID: "46038", Name: "Attack on Titan: The Final Season - Final Chapters Part 1", Movie: true,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, err := titlebuilder.Build(tt.selected, load(t, tt.fixture), nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := shapeOf(title); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Build(%s)\n got %+v\nwant %+v", tt.selected, got, tt.want)
			}
		})
	}
}

func TestBuildEpisodes(t *testing.T) {
	dandadan, err := titlebuilder.Build("48269", load(t, "dandadan"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := titlebuilder.Episode{Number: 1, Title: "That's How Love Starts, Ya Know!", AirDate: "2024-10-04"}
	if got := dandadan.Seasons[0].Episodes[0]; got != want {
		t.Errorf("Dandadan E1 = %+v, want %+v", got, want)
	}
	if s3 := dandadan.Seasons[2]; s3.StartDate != "2027-12-31" || s3.Episodes != nil {
		t.Errorf("Dandadan S3 = %s with %d Episodes, want announced for 2027-12-31 with none", s3.StartDate, len(s3.Episodes))
	}

	onePiece, err := titlebuilder.Build("12", load(t, "one-piece"), nil)
	if err != nil {
		t.Fatal(err)
	}
	eps := onePiece.Seasons[0].Episodes
	if last := eps[len(eps)-1]; last.Number != 1106 || last.Title != "Trouble Occurs! Seek Dr. Vegapunk!" {
		t.Errorf("One Piece last Episode = %+v", last)
	}
	for i, ep := range eps {
		if ep.Number != i+1 {
			t.Fatalf("One Piece Episode at %d is numbered %d", i, ep.Number)
		}
	}

	movie, err := titlebuilder.Build("42586", load(t, "demon-slayer"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if movie.Seasons != nil {
		t.Errorf("Movie has Seasons: %+v", movie.Seasons)
	}
}

func TestBuildStreaming(t *testing.T) {
	title, err := titlebuilder.Build("48269", load(t, "dandadan"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(title.Seasons[0].Streaming); n != 3 {
		t.Errorf("Dandadan S1 has %d streaming links, want 3", n)
	}
	if title.Seasons[0].CoverURL == "" || title.CoverURL != title.Seasons[0].CoverURL {
		t.Errorf("Title cover %q, want the first Season's %q", title.CoverURL, title.Seasons[0].CoverURL)
	}
}

func TestBuildErrors(t *testing.T) {
	entries := load(t, "attack-on-titan")
	if _, err := titlebuilder.Build("999999", entries, nil); !errors.Is(err, titlebuilder.ErrNotFound) {
		t.Errorf("unknown entry: err = %v, want ErrNotFound", err)
	}
	if _, err := titlebuilder.Build("46301", entries, nil); !errors.Is(err, titlebuilder.ErrNotATitle) {
		t.Errorf("music video: err = %v, want ErrNotATitle", err)
	}
}
