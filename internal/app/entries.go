package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
)

// Status is where an Entry stands. It only ever changes by hand.
type Status string

// The Statuses an Entry can have.
const (
	StatusPlanning  Status = "planning"
	StatusWatching  Status = "watching"
	StatusCompleted Status = "completed"
	StatusPaused    Status = "paused"
	StatusDropped   Status = "dropped"
)

// statuses are the valid Statuses, in the order they are offered.
var statuses = []Status{StatusPlanning, StatusWatching, StatusCompleted, StatusPaused, StatusDropped}

// Selection is what to add to an Entry from a Title's page.
type Selection struct {
	// AllSeasons adds every Season of the Title, or the Title itself when it
	// is a Movie.
	AllSeasons bool
	// Seasons adds these Seasons, by id.
	Seasons []string
	// AllRelated adds every Related Title, each to an Entry of its own.
	AllRelated bool
	// Related adds these Related Titles, by id, each to an Entry of its own.
	Related []string
}

// EntrySummary is an Entry as lists show it.
type EntrySummary struct {
	// ID is weebs' id for the Entry.
	ID int64
	// GroupID and GroupName are the Group of a Group Entry; 0 and "" for a
	// Personal Entry.
	GroupID   int64
	GroupName string
	// Owner is the Username of a Personal Entry's User; "" for a Group Entry.
	Owner string
	// TitleID, Name, CoverURL and Movie describe the Title, as weebs stored
	// it.
	TitleID  string
	Name     string
	CoverURL string
	Movie    bool
	// Seasons is how many of the Title's Seasons the Entry covers, and
	// TitleSeasons how many the Title has; both 0 for a Movie.
	Seasons      int
	TitleSeasons int
	// Status is where the Entry stands.
	Status Status
	// Private is true for a Personal Entry its User hides from their Groups.
	Private bool
	// HiddenScores is true while a Group Entry keeps Members' Scores hidden
	// from each other; always false for a Personal Entry.
	HiddenScores bool
}

// TitleEntry is an Entry as a Title's page shows it: where the Title already
// is, and which of its Seasons that Entry covers.
type TitleEntry struct {
	EntrySummary
	// SeasonIDs are the ids of the Seasons the Entry covers, in the Title's
	// order; none for a Movie.
	SeasonIDs []string
}

// Entry is an Entry with its Title, as its page shows it.
type Entry struct {
	EntrySummary
	// Title is weebs' stored copy of the Title.
	Title Title
	// SeasonIDs are the ids of the Seasons the Entry covers, in the Title's
	// order; none for a Movie.
	SeasonIDs []string
}

var (
	// ErrNoEntry means there is no such Entry, or the User may not see it.
	ErrNoEntry = errors.New("app: no such entry")
	// ErrEmptySelection means a Selection adds nothing.
	ErrEmptySelection = errors.New("app: nothing selected")
	// ErrUnknownSeason means a Selection names a Season the Title doesn't
	// have, or an Entry doesn't cover.
	ErrUnknownSeason = errors.New("app: no such season")
	// ErrUnknownRelated means a Selection names a Related Title the Title
	// doesn't list.
	ErrUnknownRelated = errors.New("app: no such related title")
	// ErrInvalidStatus means a Status isn't one of the five.
	ErrInvalidStatus = errors.New("app: invalid status")
	// ErrNotPlanning means a change is only allowed while a Group Entry is
	// in Planning: deleting it, or switching Hidden Scores.
	ErrNotPlanning = errors.New("app: entry is not in planning")
	// ErrLastSeason means removing the only Season an Entry covers; delete
	// the Entry instead.
	ErrLastSeason = errors.New("app: entry's last season")
	// ErrNotPersonal means a setting only Personal Entries have.
	ErrNotPersonal = errors.New("app: not a personal entry")
	// ErrNotGroupEntry means a setting only Group Entries have.
	ErrNotGroupEntry = errors.New("app: not a group entry")
	// ErrMovie means hiding the Scores of a Movie, which a Group watches
	// together, so its Scores are never hidden.
	ErrMovie = errors.New("app: movies never hide scores")
)

// AddToEntries adds what sel selects of Title titleID (any of its Seasons'
// ids) to Entries: of Group groupID, of which u must be a Member, or u's
// Personal Entries when groupID is 0. Seasons join the owner's Entry for the
// Title, which is created in Planning if there is none; each Related Title
// selected goes into an Entry of its own with all its Seasons. The Titles
// are stored, so Entries no longer need the Catalogue. It returns the
// Entries it added to.
//
// It returns ErrNoGroup when u isn't a Member, ErrEmptySelection,
// ErrUnknownSeason or ErrUnknownRelated for a bad Selection, and the errors
// of Title when the Catalogue can't give a Title.
func (a *App) AddToEntries(ctx context.Context, u User, groupID int64, titleID string, sel Selection) ([]EntrySummary, error) {
	if groupID != 0 {
		if _, err := a.Group(ctx, u, groupID); err != nil {
			return nil, err
		}
	}
	t, err := a.titleForEntry(ctx, titleID)
	if err != nil {
		return nil, err
	}
	seasons, addTitle, err := selectedSeasons(t, sel)
	if err != nil {
		return nil, err
	}
	related, err := selectedRelated(t, sel)
	if err != nil {
		return nil, err
	}
	if !addTitle && len(related) == 0 {
		return nil, ErrEmptySelection
	}

	var ids []int64
	if addTitle {
		id, err := a.addToEntry(ctx, u, groupID, t, seasons)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	for _, rid := range related {
		rt, err := a.titleForEntry(ctx, rid)
		if err != nil {
			return nil, err
		}
		id, err := a.addToEntry(ctx, u, groupID, rt, seasonIDs(rt.Seasons))
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return a.entrySummaries(ctx, `e.id = ANY($1)`, ids)
}

// selectedSeasons returns the ids of the Seasons of t that sel selects, and
// whether it selects t itself.
func selectedSeasons(t Title, sel Selection) ([]string, bool, error) {
	all := seasonIDs(t.Seasons)
	if sel.AllSeasons {
		return all, true, nil
	}
	if t.Movie && len(sel.Seasons) > 0 {
		return nil, false, ErrUnknownSeason
	}
	for _, id := range sel.Seasons {
		if !slices.Contains(all, id) {
			return nil, false, ErrUnknownSeason
		}
	}
	return sel.Seasons, len(sel.Seasons) > 0, nil
}

// selectedRelated returns the ids of the Related Titles of t that sel
// selects.
func selectedRelated(t Title, sel Selection) ([]string, error) {
	var all []string
	for _, r := range t.Related {
		all = append(all, r.ID)
	}
	if sel.AllRelated {
		return all, nil
	}
	for _, id := range sel.Related {
		if !slices.Contains(all, id) {
			return nil, ErrUnknownRelated
		}
	}
	return sel.Related, nil
}

// addToEntry adds seasons to the Entry of Title t owned by Group groupID, or
// by u when it is 0, creating the Entry in Planning if needed, and returns
// its id. A new Group Entry hides Scores, unless t is a Movie.
func (a *App) addToEntry(ctx context.Context, u User, groupID int64, t Title, seasons []string) (int64, error) {
	titleID := t.ID
	var id int64
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		if groupID != 0 {
			_, err = tx.Exec(ctx, `
				INSERT INTO entries (title_id, group_id, hidden_scores, created_at) VALUES ($1, $2, $3, $4)
				ON CONFLICT (group_id, title_id) WHERE group_id IS NOT NULL DO NOTHING`,
				titleID, groupID, !t.Movie, a.clock.Now())
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO entries (title_id, user_id, hidden_scores, created_at) VALUES ($1, $2, false, $3)
				ON CONFLICT (user_id, title_id) WHERE user_id IS NOT NULL DO NOTHING`,
				titleID, u.ID, a.clock.Now())
		}
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			SELECT id FROM entries WHERE title_id = $1 AND (group_id = $2 OR (group_id IS NULL AND user_id = $3))`,
			titleID, nullID(groupID), personalOwner(u, groupID)).Scan(&id)
		if err != nil {
			return err
		}
		for _, s := range seasons {
			if _, err := tx.Exec(ctx, `INSERT INTO entry_seasons (entry_id, season_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, s); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("add to entry: %w", err)
	}
	return id, nil
}

// personalOwner is the user_id a Personal Entry of u has; nil for a Group's.
func personalOwner(u User, groupID int64) *int64 {
	if groupID != 0 {
		return nil
	}
	return &u.ID
}

// Entries returns the Entries of Group groupID, of which u must be a Member,
// or u's Personal Entries when groupID is 0, by Title name.
//
// It returns ErrNoGroup when u isn't a Member.
func (a *App) Entries(ctx context.Context, u User, groupID int64) ([]EntrySummary, error) {
	if groupID == 0 {
		return a.entrySummaries(ctx, `e.user_id = $1`, u.ID)
	}
	if _, err := a.Group(ctx, u, groupID); err != nil {
		return nil, err
	}
	return a.entrySummaries(ctx, `e.group_id = $1`, groupID)
}

// TitleEntries returns the Entries that u's Groups and u have for any of
// titleIDs, such as a Title and its Related Titles: where they already are,
// with the Seasons each Entry covers.
func (a *App) TitleEntries(ctx context.Context, u User, titleIDs ...string) ([]TitleEntry, error) {
	summaries, err := a.entrySummaries(ctx, `e.title_id = ANY($1) AND (e.user_id = $2 OR e.group_id IN (
		SELECT group_id FROM memberships WHERE user_id = $2 AND left_at IS NULL))`, titleIDs, u.ID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(summaries))
	for i, e := range summaries {
		ids[i] = e.ID
	}
	seasons, err := a.seasonsOfEntries(ctx, ids)
	if err != nil {
		return nil, err
	}
	entries := make([]TitleEntry, len(summaries))
	for i, e := range summaries {
		entries[i] = TitleEntry{EntrySummary: e, SeasonIDs: seasons[e.ID]}
	}
	return entries, nil
}

// seasonsOfEntries returns the ids of the Seasons each of Entries ids covers,
// in their Titles' order, by Entry id.
func (a *App) seasonsOfEntries(ctx context.Context, ids []int64) (map[int64][]string, error) {
	rows, err := a.db.Query(ctx, `
		SELECT s.entry_id, s.season_id
		FROM entry_seasons s JOIN entries e ON e.id = s.entry_id JOIN titles t ON t.id = e.title_id
		LEFT JOIN LATERAL (
			SELECT x.ord FROM jsonb_array_elements(t.data->'Seasons') WITH ORDINALITY AS x(season, ord)
			WHERE x.season->>'ID' = s.season_id
		) o ON true
		WHERE s.entry_id = ANY($1)
		ORDER BY s.entry_id, o.ord`, ids)
	if err != nil {
		return nil, fmt.Errorf("seasons of entries: %w", err)
	}
	seasons := map[int64][]string{}
	var id int64
	var season string
	_, err = pgx.ForEachRow(rows, []any{&id, &season}, func() error {
		seasons[id] = append(seasons[id], season)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("seasons of entries: %w", err)
	}
	return seasons, nil
}

// Entry returns Entry id with its Title. u may see their own Personal
// Entries, their Groups' Entries, and Personal Entries of Users they share a
// Group with that aren't Private.
//
// It returns ErrNoEntry when there is no such Entry or u may not see it.
func (a *App) Entry(ctx context.Context, u User, id int64) (Entry, error) {
	summaries, err := a.entrySummaries(ctx, `e.id = $1 AND (`+visibleTo+`)`, id, u.ID)
	if err != nil {
		return Entry{}, err
	}
	if len(summaries) == 0 {
		return Entry{}, ErrNoEntry
	}
	e := Entry{EntrySummary: summaries[0]}
	t, ok, err := a.storedTitle(ctx, e.TitleID)
	if err != nil {
		return Entry{}, err
	}
	if !ok {
		return Entry{}, fmt.Errorf("entry %d: title %s isn't stored", id, e.TitleID)
	}
	e.Title = t
	covered, err := a.entrySeasons(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	for _, s := range t.Seasons {
		if slices.Contains(covered, s.ID) {
			e.SeasonIDs = append(e.SeasonIDs, s.ID)
		}
	}
	return e, nil
}

// visibleTo is the condition on entries e that the User $2 may see.
const visibleTo = `e.user_id = $2
	OR e.group_id IN (SELECT group_id FROM memberships WHERE user_id = $2 AND left_at IS NULL)
	OR (NOT e.private AND e.user_id IN (
		SELECT o.user_id FROM memberships o JOIN memberships m ON m.group_id = o.group_id
		WHERE m.user_id = $2 AND m.left_at IS NULL AND o.left_at IS NULL))`

// SetEntryStatus sets the Status of Entry id, which u must own: theirs, or
// their Group's.
//
// It returns ErrNoEntry when u doesn't own it and ErrInvalidStatus for an
// unknown Status.
func (a *App) SetEntryStatus(ctx context.Context, u User, id int64, s Status) error {
	if !slices.Contains(statuses, s) {
		return ErrInvalidStatus
	}
	if _, err := a.ownedEntry(ctx, u, id); err != nil {
		return err
	}
	return a.exec(ctx, "set status", `UPDATE entries SET status = $2 WHERE id = $1`, id, s)
}

// SetEntryPrivate hides u's Personal Entry id from their Groups, or shows
// it again.
//
// It returns ErrNoEntry when u doesn't own it and ErrNotPersonal for a Group
// Entry.
func (a *App) SetEntryPrivate(ctx context.Context, u User, id int64, private bool) error {
	e, err := a.ownedEntry(ctx, u, id)
	if err != nil {
		return err
	}
	if e.GroupID != 0 {
		return ErrNotPersonal
	}
	return a.exec(ctx, "set private", `UPDATE entries SET private = $2 WHERE id = $1`, id, private)
}

// SetHiddenScores switches Hidden Scores of Group Entry id, of whose Group u
// must be a Member, while it is in Planning.
//
// It returns ErrNoEntry when u doesn't own it, ErrNotGroupEntry for a
// Personal Entry, ErrMovie for a Movie, and ErrNotPlanning once it has left
// Planning.
func (a *App) SetHiddenScores(ctx context.Context, u User, id int64, hidden bool) error {
	e, err := a.ownedEntry(ctx, u, id)
	if err != nil {
		return err
	}
	switch {
	case e.GroupID == 0:
		return ErrNotGroupEntry
	case e.Movie:
		return ErrMovie
	case e.Status != StatusPlanning:
		return ErrNotPlanning
	}
	return a.exec(ctx, "set hidden scores", `UPDATE entries SET hidden_scores = $2 WHERE id = $1`, id, hidden)
}

// RemoveSeason takes Season seasonID out of Entry id, which u must own.
// Until Episodes can be ticked and scored, any Season can be taken out but
// the last one.
//
// It returns ErrNoEntry when u doesn't own it, ErrUnknownSeason when the
// Entry doesn't cover the Season, and ErrLastSeason for its only Season.
func (a *App) RemoveSeason(ctx context.Context, u User, id int64, seasonID string) error {
	if _, err := a.ownedEntry(ctx, u, id); err != nil {
		return err
	}
	covered, err := a.entrySeasons(ctx, id)
	if err != nil {
		return err
	}
	switch {
	case !slices.Contains(covered, seasonID):
		return ErrUnknownSeason
	case len(covered) == 1:
		return ErrLastSeason
	}
	return a.exec(ctx, "remove season", `DELETE FROM entry_seasons WHERE entry_id = $1 AND season_id = $2`, id, seasonID)
}

// DeleteEntry deletes Entry id, which u must own. A Group Entry can only be
// deleted while in Planning; after that it can only be Dropped.
//
// It returns ErrNoEntry when u doesn't own it and ErrNotPlanning for a Group
// Entry that has left Planning.
func (a *App) DeleteEntry(ctx context.Context, u User, id int64) error {
	e, err := a.ownedEntry(ctx, u, id)
	if err != nil {
		return err
	}
	if e.GroupID != 0 && e.Status != StatusPlanning {
		return ErrNotPlanning
	}
	return a.exec(ctx, "delete entry", `DELETE FROM entries WHERE id = $1`, id)
}

// ownedEntry returns Entry id when u may change it: their Personal Entry, or
// an Entry of a Group they are a Member of.
func (a *App) ownedEntry(ctx context.Context, u User, id int64) (EntrySummary, error) {
	summaries, err := a.entrySummaries(ctx, `e.id = $1 AND (e.user_id = $2 OR e.group_id IN (
		SELECT group_id FROM memberships WHERE user_id = $2 AND left_at IS NULL))`, id, u.ID)
	if err != nil {
		return EntrySummary{}, err
	}
	if len(summaries) == 0 {
		return EntrySummary{}, ErrNoEntry
	}
	return summaries[0], nil
}

// entrySummaries returns the Entries e matching where, by Title name.
func (a *App) entrySummaries(ctx context.Context, where string, args ...any) ([]EntrySummary, error) {
	rows, err := a.db.Query(ctx, `
		SELECT e.id, coalesce(e.group_id, 0), coalesce(g.name, ''), coalesce(u.username, ''),
			e.title_id, t.data->>'Name', coalesce(t.data->>'CoverURL', ''), coalesce((t.data->>'Movie')::boolean, false),
			(SELECT count(*) FROM entry_seasons s WHERE s.entry_id = e.id),
			CASE jsonb_typeof(t.data->'Seasons') WHEN 'array' THEN jsonb_array_length(t.data->'Seasons') ELSE 0 END,
			e.status, e.private, e.hidden_scores
		FROM entries e JOIN titles t ON t.id = e.title_id
		LEFT JOIN groups g ON g.id = e.group_id LEFT JOIN users u ON u.id = e.user_id
		WHERE `+where+`
		ORDER BY lower(t.data->>'Name'), e.id`, args...)
	if err != nil {
		return nil, fmt.Errorf("entries: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (EntrySummary, error) {
		var e EntrySummary
		err := row.Scan(&e.ID, &e.GroupID, &e.GroupName, &e.Owner, &e.TitleID, &e.Name, &e.CoverURL, &e.Movie,
			&e.Seasons, &e.TitleSeasons, &e.Status, &e.Private, &e.HiddenScores)
		return e, err
	})
}

// entrySeasons returns the ids of the Seasons Entry id covers.
func (a *App) entrySeasons(ctx context.Context, id int64) ([]string, error) {
	rows, err := a.db.Query(ctx, `SELECT season_id FROM entry_seasons WHERE entry_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("entry seasons: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// exec runs a statement that changes data, naming what it does in errors.
func (a *App) exec(ctx context.Context, what, sql string, args ...any) error {
	if _, err := a.db.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

// seasonIDs returns the ids of seasons.
func seasonIDs(seasons []Season) []string {
	ids := make([]string, len(seasons))
	for i, s := range seasons {
		ids[i] = s.ID
	}
	return ids
}
