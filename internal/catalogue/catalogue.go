// Package catalogue holds the Catalogue's data as weebs receives it: Kitsu's
// entries (one per season, movie, special, ...) and the typed relations between
// them, and TMDB's Shows, which fill gaps in Kitsu's Episodes. The Title
// Builder turns these into Titles; the Kitsu and TMDB adapters fetch them.
package catalogue

import (
	"errors"
	"time"
)

// ErrNotFound means the Catalogue has no such entry, or no Show matching the
// one asked for.
var ErrNotFound = errors.New("catalogue: not found")

// Subtype is Kitsu's kind of entry.
type Subtype string

// The Subtypes Kitsu uses.
const (
	SubtypeTV      Subtype = "TV"      // a broadcast series, usually one season
	SubtypeONA     Subtype = "ONA"     // a series released online
	SubtypeOVA     Subtype = "OVA"     // a direct-to-video release
	SubtypeMovie   Subtype = "movie"   // a film
	SubtypeSpecial Subtype = "special" // an extra episode or set of episodes
	SubtypeMusic   Subtype = "music"   // a music video
)

// Role is how Kitsu relates one entry to another, read as
// "<destination> is the <role> of <source>".
type Role string

// The Roles Kitsu uses.
const (
	RoleSequel             Role = "sequel"              // continues the story
	RolePrequel            Role = "prequel"             // comes before in the story
	RoleSummary            Role = "summary"             // a recap
	RoleAlternativeVersion Role = "alternative_version" // a recut or retelling of the same story
	RoleAlternativeSetting Role = "alternative_setting" // the same characters in another setting
	RoleSideStory          Role = "side_story"          // set alongside the main story
	RoleParentStory        Role = "parent_story"        // the main story a side story belongs to
	RoleFullStory          Role = "full_story"          // the full work a summary is drawn from
	RoleSpinoff            Role = "spinoff"             // a separate work built on this one
	RoleCharacter          Role = "character"           // shares characters, e.g. crossovers and adverts
	RoleOther              Role = "other"               // any other connection
)

// Entry is one Kitsu anime entry.
type Entry struct {
	// ID is Kitsu's anime id.
	ID string `json:"id"`
	// Name is Kitsu's canonical title for the entry, usually romaji, e.g.
	// "Kimetsu no Yaiba".
	Name string `json:"name"`
	// EnglishName is the entry's English title, e.g. "Demon Slayer: Kimetsu
	// no Yaiba"; empty when Kitsu has none.
	EnglishName string `json:"englishName,omitempty"`
	// AltNames are the other names Kitsu knows the entry by: its titles in
	// other languages and scripts (e.g. "葬送のフリーレン") and
	// abbreviations, without Name and EnglishName.
	AltNames []string `json:"altNames,omitempty"`
	// Subtype is what kind of entry it is.
	Subtype Subtype `json:"subtype"`
	// EpisodeCount is how many episodes Kitsu says it has; 0 when Kitsu
	// doesn't know yet.
	EpisodeCount int `json:"episodeCount,omitempty"`
	// EpisodeLength is how long an episode runs, in minutes, or the whole
	// entry for a movie; 0 when Kitsu doesn't know.
	EpisodeLength int `json:"episodeLength,omitempty"`
	// StartDate is when it started airing, as YYYY-MM-DD. It may be a
	// placeholder for announced entries and is empty when unknown.
	StartDate string `json:"startDate,omitempty"`
	// Status is Kitsu's airing status: finished, current, upcoming, tba or
	// unreleased.
	Status string `json:"status,omitempty"`
	// CoverURL is the entry's poster image; empty when Kitsu has none.
	CoverURL string `json:"coverUrl,omitempty"`
	// Relations link this entry to other anime entries. They are only
	// filled for entries on the selected entry's chain; entries seen only
	// as another entry's relation have none.
	Relations []Relation `json:"relations,omitempty"`
	// Detailed is true when Episodes and Streaming were fetched for this
	// entry. When false they are empty because they were not fetched, not
	// because Kitsu has none.
	Detailed bool `json:"detailed,omitempty"`
	// Episodes are the episodes Kitsu lists for the entry, ordered by
	// number. They may include Placeholders.
	Episodes []Episode `json:"episodes,omitempty"`
	// Streaming lists where the entry can be watched.
	Streaming []StreamingLink `json:"streaming,omitempty"`
}

// Relation points from an Entry to another anime entry.
type Relation struct {
	// Role is what the other entry is to this one.
	Role Role `json:"role"`
	// ID is the other entry's Kitsu id.
	ID string `json:"id"`
}

// Episode is one episode as Kitsu lists it under an entry.
type Episode struct {
	// Number counts from 1 within the entry.
	Number int `json:"number"`
	// Title is the episode's title; empty when Kitsu has none.
	Title string `json:"title,omitempty"`
	// AirDate is when the episode first aired, as YYYY-MM-DD; empty when
	// unknown.
	AirDate string `json:"airDate,omitempty"`
	// Length is how long the episode runs, in minutes; 0 when unknown.
	Length int `json:"length,omitempty"`
}

// Placeholder reports whether Kitsu lists the episode without knowing
// anything about it. Kitsu lists such placeholders for episodes that haven't
// aired, sometimes hundreds of them.
func (e Episode) Placeholder() bool {
	return e.Title == "" && e.AirDate == ""
}

// StreamingLink is where an entry can be watched.
type StreamingLink struct {
	// Site is the streaming service's name, e.g. "Crunchyroll".
	Site string `json:"site"`
	// URL is the entry's page on that service.
	URL string `json:"url"`
	// LogoURL is the service's logo; empty when unknown.
	LogoURL string `json:"logoUrl,omitempty"`
}

// Show is an anime as TMDB lists it, in German: a TV show, or a movie (which
// has no seasons). TMDB splits seasons its own way (merged cours, arc
// splits), so the Title Builder maps Kitsu's Seasons onto the run of all its
// episodes by air date rather than onto TMDB's seasons. An anime Kitsu
// doesn't list is built from its Show alone.
type Show struct {
	// ID is TMDB's TV show or movie id; the two are separate id spaces.
	ID int `json:"id"`
	// Movie is true for a movie, false for a TV show.
	Movie bool `json:"movie,omitempty"`
	// Name is TMDB's German name, e.g. "Frieren - Nach dem Ende der Reise";
	// empty when TMDB has no German name.
	Name string `json:"name,omitempty"`
	// OriginalName is the name in its original language, e.g. "葬送のフリーレン".
	OriginalName string `json:"originalName,omitempty"`
	// CoverURL is TMDB's poster image; empty when it has none.
	CoverURL string `json:"coverUrl,omitempty"`
	// Overview is TMDB's German plot summary of the show or movie; empty when
	// TMDB has none in German.
	Overview string `json:"overview,omitempty"`
	// FirstAirDate is when its first episode aired, or the movie was
	// released, as YYYY-MM-DD.
	FirstAirDate string `json:"firstAirDate,omitempty"`
	// Runtime is how long a movie runs, in minutes; 0 when unknown or not
	// fetched, and for TV shows.
	Runtime int `json:"runtime,omitempty"`
	// Seasons are TMDB's regular seasons, ordered by number. Specials
	// (TMDB's season 0) are left out. A movie, or a show found without
	// fetching its seasons, has none.
	Seasons []ShowSeason `json:"seasons,omitempty"`
	// Streaming lists the services that stream it in Germany (flat rate,
	// free or with ads), as TMDB has them from JustWatch; each links to
	// TMDB's overview of where to watch it. Only filled when fetched.
	Streaming []StreamingLink `json:"streaming,omitempty"`
}

// Episodes returns the episodes of all of s's Seasons as one run, ordered by
// season and number.
func (s *Show) Episodes() []ShowEpisode {
	var eps []ShowEpisode
	for _, season := range s.Seasons {
		eps = append(eps, season.Episodes...)
	}
	return eps
}

// ShowSeason is one season as TMDB lists it, which may not match a Season of
// weebs.
type ShowSeason struct {
	// Number is TMDB's season number, from 1.
	Number int `json:"number"`
	// Name is TMDB's German name for the season, often just "Staffel 1".
	Name string `json:"name,omitempty"`
	// AirDate is when its first episode aired, as YYYY-MM-DD; empty when
	// unknown.
	AirDate string `json:"airDate,omitempty"`
	// CoverURL is TMDB's poster for the season; empty when it has none.
	CoverURL string `json:"coverUrl,omitempty"`
	// Overview is TMDB's German plot summary of the season; empty when TMDB
	// has none in German.
	Overview string `json:"overview,omitempty"`
	// Episodes are the season's episodes, ordered by number.
	Episodes []ShowEpisode `json:"episodes,omitempty"`
}

// ShowEpisode is one episode as TMDB lists it.
type ShowEpisode struct {
	// Season is TMDB's season number, from 1.
	Season int `json:"season"`
	// Number is TMDB's episode number. It usually counts from 1 within the
	// season, but some shows number all their episodes in one run.
	Number int `json:"number"`
	// Title is the episode's German title; empty when TMDB has none, or
	// only a stand-in such as "Folge 12".
	Title string `json:"title,omitempty"`
	// AirDate is when the episode first aired, as YYYY-MM-DD; empty when
	// unknown.
	AirDate string `json:"airDate,omitempty"`
	// Runtime is how long the episode runs, in minutes; 0 when unknown.
	Runtime int `json:"runtime,omitempty"`
}

// WithinADay reports whether a and b, both YYYY-MM-DD, are at most one day
// apart. Kitsu and TMDB often date the same broadcast a day apart because of
// time zones. It is false when either date is missing or malformed.
func WithinADay(a, b string) bool {
	ta, errA := time.Parse(time.DateOnly, a)
	tb, errB := time.Parse(time.DateOnly, b)
	if errA != nil || errB != nil {
		return false
	}
	return ta.Sub(tb).Abs() <= 24*time.Hour
}
