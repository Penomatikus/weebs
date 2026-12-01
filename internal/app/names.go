package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

// The Catalogues can't suggest what a misspelled query meant: Kitsu answers
// "windbreaker" with "D.I.C.E." and TMDB with nothing. So weebs keeps the
// names of the primary Catalogue's most popular anime and compares a query
// that found nothing against them.

const (
	// nameIndexSize is how many of the primary Catalogue's most popular
	// anime the name list holds.
	nameIndexSize = 5000
	// nameIndexLifetime is how long the name list is used before it is
	// fetched again.
	nameIndexLifetime = 24 * time.Hour
	// nameIndexTimeout bounds fetching the name list in the background.
	nameIndexTimeout = 5 * time.Minute
	// maxSuggestions is how many names a search suggests at most.
	maxSuggestions = 3
	// minSuggestionScore is how similar, from 0 to 1, a name must be to a
	// query to be suggested (see similarity).
	minSuggestionScore = 0.6
	// suggestionSpread is how much less similar than the best suggestion
	// the others may be.
	suggestionSpread = 0.1
	// minWholeNameScore is how similar a whole name must be to the query
	// (see wholeSimilarity), so a similar stretch inside an unrelated name
	// ("to kill" in "Dressed to Kill" for "tokio gul") doesn't count.
	minWholeNameScore = 0.25
	// minSuggestionQuery is how many letters and digits a query needs for
	// suggestions; shorter ones are similar to too much.
	minSuggestionQuery = 4
)

// indexedName is one name of an anime in the name list.
type indexedName struct {
	entryID string
	rank    int // the anime's popularity, from 0
	name    string
	key     []rune // nameKey(name)
}

// nameIndex is the App's copy of the name list.
type nameIndex struct {
	mu         sync.Mutex
	names      []indexedName
	refreshed  time.Time
	loaded     bool // whether the database's copy was read
	refreshing atomic.Bool
}

// RefreshNames fetches the names of the primary Catalogue's most popular
// anime and stores them, replacing the old list. Search uses the list to
// suggest names for queries that found nothing, and refreshes it in the
// background once a day; call this to fill it at startup.
func (a *App) RefreshNames(ctx context.Context) error {
	popular, err := a.primary.Popular(ctx, nameIndexSize)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
	}
	var names []indexedName
	for rank, e := range popular {
		var seen []string
		for _, n := range namesOf(e) {
			key := nameKey(n)
			if key != "" && !slices.Contains(seen, key) {
				seen = append(seen, key)
				names = append(names, indexedName{entryID: e.ID, rank: rank, name: n, key: []rune(key)})
			}
		}
	}
	now := a.clock.Now()
	if err := a.storeNames(ctx, names, now); err != nil {
		return err
	}
	ix := &a.names
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.names, ix.refreshed, ix.loaded = names, now, true
	return nil
}

// RefreshNamesIfStale starts refreshing the name list in the background
// when it is missing or older than a day.
func (a *App) RefreshNamesIfStale(ctx context.Context) {
	a.currentNames(ctx)
}

// storeNames replaces the database's copy of the name list, when the App has
// a database.
func (a *App) storeNames(ctx context.Context, names []indexedName, refreshed time.Time) error {
	if a.db == nil {
		return nil
	}
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM anime_names`); err != nil {
			return err
		}
		rows := make([][]any, len(names))
		for i, n := range names {
			rows[i] = []any{n.entryID, n.rank, n.name}
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"anime_names"}, []string{"entry_id", "rank", "name"}, pgx.CopyFromRows(rows)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO anime_names_refresh (id, refreshed_at) VALUES (true, $1)
			ON CONFLICT (id) DO UPDATE SET refreshed_at = excluded.refreshed_at`, refreshed)
		return err
	})
}

// loadNames reads the database's copy of the name list; none when it has
// none.
func (a *App) loadNames(ctx context.Context) ([]indexedName, time.Time, error) {
	var refreshed time.Time
	err := a.db.QueryRow(ctx, `SELECT refreshed_at FROM anime_names_refresh`).Scan(&refreshed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, err
	}
	rows, err := a.db.Query(ctx, `SELECT entry_id, rank, name FROM anime_names ORDER BY rank`)
	if err != nil {
		return nil, time.Time{}, err
	}
	names, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (indexedName, error) {
		var n indexedName
		err := row.Scan(&n.entryID, &n.rank, &n.name)
		n.key = []rune(nameKey(n.name))
		return n, err
	})
	return names, refreshed, err
}

// currentNames returns the name list, reading the database's copy the first
// time, and starts refreshing it in the background when it is missing or
// stale.
func (a *App) currentNames(ctx context.Context) []indexedName {
	ix := &a.names
	ix.mu.Lock()
	if !ix.loaded && a.db != nil {
		names, refreshed, err := a.loadNames(ctx)
		if err != nil {
			slog.WarnContext(ctx, "reading the name list failed", "err", err)
		} else {
			ix.names, ix.refreshed = names, refreshed
		}
		ix.loaded = true
	}
	names, stale := ix.names, ix.refreshed.IsZero() || a.clock.Now().Sub(ix.refreshed) >= nameIndexLifetime
	ix.mu.Unlock()

	if stale && ix.refreshing.CompareAndSwap(false, true) {
		go func() {
			defer ix.refreshing.Store(false)
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), nameIndexTimeout)
			defer cancel()
			if err := a.RefreshNames(ctx); err != nil {
				slog.WarnContext(ctx, "refreshing the name list failed", "err", err)
			}
		}()
	}
	return names
}

// suggestions returns up to maxSuggestions names from the name list that
// query is most like: most similar first and the more popular anime first
// among equals, one name per anime, and none much less similar than the
// best. A name that only extends one already suggested, such as "Jujutsu
// Kaisen 0" after "Jujutsu Kaisen", is left out: searching the shorter one
// finds it too.
func (a *App) suggestions(ctx context.Context, query string) []string {
	q := []rune(nameKey(query))
	if len(q) < minSuggestionQuery {
		return nil
	}
	type candidate struct {
		indexedName
		score float64
	}
	best := map[string]candidate{} // by entry id
	top := 0.0
	for _, n := range a.currentNames(ctx) {
		score := similarity(q, n.key)
		if score < minSuggestionScore || wholeSimilarity(q, n.key) < minWholeNameScore {
			continue
		}
		top = max(top, score)
		old, ok := best[n.entryID]
		if !ok || score > old.score || (score == old.score && len(n.name) < len(old.name)) {
			best[n.entryID] = candidate{n, score}
		}
	}
	ranked := slices.SortedFunc(func(yield func(candidate) bool) {
		for _, c := range best {
			if c.score >= top-suggestionSpread && !yield(c) {
				return
			}
		}
	}, func(x, y candidate) int {
		return cmp.Or(cmp.Compare(y.score, x.score), cmp.Compare(x.rank, y.rank), cmp.Compare(x.name, y.name))
	})

	var names []string
	var keys []string
	for _, c := range ranked {
		key := string(c.key)
		if slices.ContainsFunc(keys, func(k string) bool { return strings.HasPrefix(key, k) }) {
			continue
		}
		names, keys = append(names, c.name), append(keys, key)
		if len(names) == maxSuggestions {
			break
		}
	}
	return names
}

// wholeSimilarity rates from 0 to 1 how alike query and name, both
// nameKeys, are as a whole: 1 minus the fewest edits that turn one into the
// other, per letter of the longer.
func wholeSimilarity(query, name []rune) float64 {
	prev := make([]int, len(name)+1)
	cur := make([]int, len(name)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(query); i++ {
		cur[0] = i
		for j := 1; j <= len(name); j++ {
			sub := prev[j-1]
			if query[i-1] != name[j-1] {
				sub++
			}
			cur[j] = min(sub, prev[j]+1, cur[j-1]+1)
		}
		prev, cur = cur, prev
	}
	return 1 - float64(prev[len(name)])/float64(max(len(query), len(name)))
}

// similarity rates from 0 to 1 how closely query, a nameKey, appears in name,
// another: 1 minus the fewest edits (insertions, deletions, substitutions)
// that turn query into some stretch of name, per letter of query. "tokiogul"
// is 3 edits from the "tokyoghoul" in "tokyoghoulre", so 0.625; a query that
// appears unchanged scores 1.
func similarity(query, name []rune) float64 {
	prev := make([]int, len(name)+1) // free start: any stretch of name
	cur := make([]int, len(name)+1)
	for i := 1; i <= len(query); i++ {
		cur[0] = i
		for j := 1; j <= len(name); j++ {
			sub := prev[j-1]
			if query[i-1] != name[j-1] {
				sub++
			}
			cur[j] = min(sub, prev[j]+1, cur[j-1]+1)
		}
		prev, cur = cur, prev
	}
	edits := slices.Min(prev) // free end
	return 1 - float64(edits)/float64(len(query))
}
