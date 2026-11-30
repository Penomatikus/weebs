// Package catalogue holds the Catalogue's data as weebs receives it: Kitsu's
// entries (one per season, movie, special, ...) and the typed relations between
// them. The Title Builder turns these into Titles; the Kitsu adapter fills them.
package catalogue

// Subtype is Kitsu's kind of entry.
type Subtype string

const (
	SubtypeTV      Subtype = "TV"
	SubtypeONA     Subtype = "ONA"
	SubtypeOVA     Subtype = "OVA"
	SubtypeMovie   Subtype = "movie"
	SubtypeSpecial Subtype = "special"
	SubtypeMusic   Subtype = "music"
)

// Role is how Kitsu relates one entry to another, read as
// "<destination> is the <role> of <source>".
type Role string

const (
	RoleSequel             Role = "sequel"
	RolePrequel            Role = "prequel"
	RoleSummary            Role = "summary"
	RoleAlternativeVersion Role = "alternative_version"
	RoleAlternativeSetting Role = "alternative_setting"
	RoleSideStory          Role = "side_story"
	RoleParentStory        Role = "parent_story"
	RoleFullStory          Role = "full_story"
	RoleSpinoff            Role = "spinoff"
	RoleCharacter          Role = "character"
	RoleOther              Role = "other"
)

// Entry is one Kitsu anime entry.
//
// Detailed is true when the adapter also fetched its Episodes and streaming
// links; for entries only seen as another entry's relation it is false and
// those fields are empty.
type Entry struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Subtype      Subtype         `json:"subtype"`
	EpisodeCount int             `json:"episodeCount,omitempty"` // 0 when Kitsu doesn't know yet
	StartDate    string          `json:"startDate,omitempty"`    // YYYY-MM-DD; may be a placeholder for announced entries
	Status       string          `json:"status,omitempty"`       // finished, current, upcoming, tba, unreleased
	CoverURL     string          `json:"coverUrl,omitempty"`
	Relations    []Relation      `json:"relations,omitempty"`
	Detailed     bool            `json:"detailed,omitempty"`
	Episodes     []Episode       `json:"episodes,omitempty"`
	Streaming    []StreamingLink `json:"streaming,omitempty"`
}

// Relation points from an Entry to another anime entry.
type Relation struct {
	Role Role   `json:"role"`
	ID   string `json:"id"`
}

// Episode is one Episode as Kitsu lists it under an entry, numbered from 1.
// Kitsu also lists placeholders for Episodes that haven't aired: those have
// neither a Title nor an AirDate.
type Episode struct {
	Number  int    `json:"number"`
	Title   string `json:"title,omitempty"`
	AirDate string `json:"airDate,omitempty"` // YYYY-MM-DD
}

// StreamingLink is where an entry can be watched.
type StreamingLink struct {
	Site string `json:"site"`
	URL  string `json:"url"`
}
