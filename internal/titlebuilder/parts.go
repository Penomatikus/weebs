package titlebuilder

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// Kitsu lists the parts of a split season as entries of their own, named
// like the season plus "Part 2" (Attack on Titan Season 3 and Season 3 Part
// 2). weebs merges them into one Season whose Episodes know their part.

// partName matches a name ending in a part, e.g. "… Part 2", "… Part II",
// "… 2nd Cour", "… Cour 2", capturing what comes before it.
var partName = regexp.MustCompile(`(?i)^(.*?)[\s:,\-–]*\b(?:part\s*(\d+|i{1,3}|iv)|(\d+)(?:st|nd|rd|th)\s+cour|cour\s*(\d+))\s*$`)

// romanParts are the roman part numbers partName knows.
var romanParts = map[string]int{"i": 1, "ii": 2, "iii": 3, "iv": 4}

// partOf returns which part of a split season name names and the season's
// name without it; ok is false when name names no part.
func partOf(name string) (part int, base string, ok bool) {
	m := partName.FindStringSubmatch(name)
	if m == nil {
		return 0, "", false
	}
	for _, g := range m[2:] {
		if g == "" {
			continue
		}
		if n, err := strconv.Atoi(g); err == nil {
			part = n
		} else {
			part = romanParts[strings.ToLower(g)]
		}
	}
	return part, strings.TrimSpace(m[1]), part > 0
}

// mergeParts merges each Season that is a later part of the Season before it
// into that Season, in the order of seasons; entries are the Seasons'
// entries, in the same order. A merged Season keeps its first part's id,
// name (without "Part 1"), start date and cover; its Episodes are numbered on
// across the parts and carry their part number, and it can be watched
// wherever any part can (on each service through its first part's link).
func mergeParts(seasons []Season, entries []*catalogue.Entry) []Season {
	if len(seasons) == 0 {
		return seasons
	}
	merged := []Season{seasons[0]}
	firsts := []*catalogue.Entry{entries[0]}
	for i := 1; i < len(seasons); i++ {
		last := len(merged) - 1
		if part, ok := laterPartOf(entries[i], firsts[last]); ok {
			merged[last] = joinPart(merged[last], seasons[i], part)
			continue
		}
		merged = append(merged, seasons[i])
		firsts = append(firsts, entries[i])
	}
	return merged
}

// laterPartOf returns which part of first's season e is, when e is a part
// after the first: one of its names is first's, or first's without "Part 1",
// plus a part number of 2 or more.
func laterPartOf(e, first *catalogue.Entry) (int, bool) {
	var bases []string
	for _, n := range []string{first.EnglishName, first.Name} {
		if n == "" {
			continue
		}
		bases = append(bases, foldName(n))
		if p, base, ok := partOf(n); ok && p == 1 {
			bases = append(bases, foldName(base))
		}
	}
	for _, n := range []string{e.EnglishName, e.Name} {
		if p, base, ok := partOf(n); ok && p >= 2 && slices.Contains(bases, foldName(base)) {
			return p, true
		}
	}
	return 0, false
}

// joinPart adds Season s, part number part, to season.
func joinPart(season Season, s Season, part int) Season {
	if season.Parts == 0 {
		season.Parts = 1
		for i := range season.Episodes {
			season.Episodes[i].Part = 1
		}
		if p, base, ok := partOf(season.Name); ok && p == 1 {
			season.Name = base
		}
	}
	for _, ep := range s.Episodes {
		ep.Number = len(season.Episodes) + 1
		ep.Part = part
		season.Episodes = append(season.Episodes, ep)
	}
	for _, l := range s.Streaming {
		sameSite := func(m catalogue.StreamingLink) bool { return m.Site == l.Site }
		if !slices.ContainsFunc(season.Streaming, sameSite) {
			season.Streaming = append(season.Streaming, l)
		}
	}
	season.Summary = cmp.Or(season.Summary, s.Summary)
	season.EpisodeRuntime = cmp.Or(medianEpisodeRuntime(season.Episodes), season.EpisodeRuntime, s.EpisodeRuntime)
	season.Parts = max(season.Parts, part)
	return season
}

// medianEpisodeRuntime returns the median runtime of the Episodes that have
// one, the lower of the two middle ones for an even count; 0 when none has.
func medianEpisodeRuntime(eps []Episode) int {
	var runtimes []int
	for _, ep := range eps {
		if ep.Runtime > 0 {
			runtimes = append(runtimes, ep.Runtime)
		}
	}
	if len(runtimes) == 0 {
		return 0
	}
	slices.Sort(runtimes)
	return runtimes[(len(runtimes)-1)/2]
}

// foldName lowers name and keeps only its letters and digits, so names
// compare regardless of punctuation: "Attack on Titan: The Final Season"
// and "Attack on Titan - The Final Season" are the same.
func foldName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}
