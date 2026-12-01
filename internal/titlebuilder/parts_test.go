package titlebuilder_test

import (
	"testing"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/catalogue/catalogtest"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

func TestBuildMergesSplitSeasons(t *testing.T) {
	aot := build(t, "attack-on-titan", "7442", catalogtest.Entries(t, "attack-on-titan"))

	if len(aot.Seasons) != 4 {
		t.Fatalf("got %d Seasons, want 4: Season 3 and the Final Season each have two parts", len(aot.Seasons))
	}
	for i, want := range []struct {
		id, name string
		parts    int
		episodes int
		firstOf2 int // index of the first Episode of part 2
	}{
		{"13569", "Attack on Titan Season 3", 2, 22, 12},
		{"42422", "Attack on Titan: The Final Season", 2, 28, 16},
	} {
		s := aot.Seasons[2+i]
		if s.ID != want.id || s.Name != want.name || s.Parts != want.parts || len(s.Episodes) != want.episodes {
			t.Errorf("Season %d = %s %q, %d parts, %d Episodes; want %+v", 3+i, s.ID, s.Name, s.Parts, len(s.Episodes), want)
			continue
		}
		last1, first2 := s.Episodes[want.firstOf2-1], s.Episodes[want.firstOf2]
		if last1.Part != 1 || first2.Part != 2 || first2.Number != want.firstOf2+1 {
			t.Errorf("%s: last of part 1 = %+v, first of part 2 = %+v", s.Name, last1, first2)
		}
		seen := map[string]bool{}
		for _, l := range s.Streaming {
			if seen[l.Site] {
				t.Errorf("%s lists %s twice", s.Name, l.Site)
			}
			seen[l.Site] = true
		}
	}
	if s := aot.Seasons[0]; s.Parts != 0 || s.Episodes[0].Part != 0 {
		t.Errorf("Season 1 = %d parts, E1 part %d; want an unsplit Season", s.Parts, s.Episodes[0].Part)
	}
}

func TestBuildMergesPartsByName(t *testing.T) {
	tests := []struct {
		first, second string
		want          []string // the Titles' Season names
	}{
		{"Show", "Show Part 2", []string{"Show"}},
		{"Show", "Show: Part II", []string{"Show"}},
		{"Show", "Show 2nd Cour", []string{"Show"}},
		{"Show Season 2 Part 1", "Show Season 2 Part 2", []string{"Show Season 2"}},
		{"Show", "Other Show Part 2", []string{"Show", "Other Show Part 2"}},
		{"Show Season 2", "Show Part 2", []string{"Show Season 2", "Show Part 2"}},
		{"Show", "Show Season 2", []string{"Show", "Show Season 2"}},
	}
	for _, tt := range tests {
		entries := []catalogue.Entry{
			{ID: "1", Name: tt.first, Subtype: catalogue.SubtypeTV, StartDate: "2020-01-01", EpisodeCount: 2,
				Relations: []catalogue.Relation{{Role: catalogue.RoleSequel, ID: "2"}}},
			{ID: "2", Name: tt.second, Subtype: catalogue.SubtypeTV, StartDate: "2020-04-01", EpisodeCount: 3,
				Relations: []catalogue.Relation{{Role: catalogue.RolePrequel, ID: "1"}}},
		}
		title := buildWith(t, "1", entries, nil)
		var got []string
		for _, s := range title.Seasons {
			got = append(got, s.Name)
		}
		if len(got) != len(tt.want) || got[0] != tt.want[0] || (len(got) == 2 && got[1] != tt.want[1]) {
			t.Errorf("%q then %q: Seasons %q, want %q", tt.first, tt.second, got, tt.want)
		}
		if len(got) == 1 && (len(title.Seasons[0].Episodes) != 5 || title.Seasons[0].Episodes[4] != (titlebuilder.Episode{Number: 5, Part: 2})) {
			t.Errorf("%q then %q: Episodes %+v, want 5 with the last of part 2", tt.first, tt.second, title.Seasons[0].Episodes)
		}
	}
}
