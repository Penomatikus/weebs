package app

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// The Catalogues' searches are fuzzy: Kitsu answers "bass x machina" with
// "Terrace House x Craft Boss". Search shows only the hits a query matches:
// every word of the query occurs in one of the hit's names, ignoring case,
// accents, spaces and punctuation, so "windbreaker" matches "Wind Breaker"
// and "attack titan" matches "Attack on Titan".

// queryWords returns the words of query, normalised as nameKey does.
func queryWords(query string) []string {
	return strings.FieldsFunc(fold(query), func(r rune) bool { return !keep(r) })
}

// matchesQuery reports whether every one of words occurs in one of names. No
// words match every name.
func matchesQuery(words, names []string) bool {
	for _, name := range names {
		key := nameKey(name)
		if key == "" {
			continue
		}
		all := true
		for _, w := range words {
			if !strings.Contains(key, w) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return len(words) == 0
}

// nameKey normalises name for comparing: lower case, without accents, and
// only letters and digits, in any script: "Frieren: Beyond Journey’s End"
// becomes "frierenbeyondjourneysend".
func nameKey(name string) string {
	return strings.Map(func(r rune) rune {
		if keep(r) {
			return r
		}
		return -1
	}, fold(name))
}

// fold lowers s and strips its accents: "Tanjirō" becomes "tanjiro".
func fold(s string) string {
	stripped, _, err := transform.String(transform.Chain(norm.NFKD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), s)
	if err != nil {
		stripped = s
	}
	return strings.ToLower(stripped)
}

// keep reports whether r counts in names: letters and digits of any script.
func keep(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
