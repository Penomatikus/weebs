package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// maxGroupName is how many characters a Group's name may have.
const maxGroupName = 40

// Group is a set of Users who commit to watching Titles together. It has no
// owner: every Member may rename it, invite people and change its Entries.
type Group struct {
	// ID is weebs' id for the Group.
	ID int64
	// Name is what its Members call it.
	Name string
	// Members is how many Users currently belong to it.
	Members int
}

// Member is a User who belongs to a Group.
type Member struct {
	// Username is the Member's Username.
	Username string
	// JoinedAt is when they first joined the Group.
	JoinedAt time.Time
}

// ErrInvalidGroupName means a Group name is empty after trimming, longer than
// maxGroupName characters or contains control characters.
var ErrInvalidGroupName = errors.New("app: invalid group name")

// ErrNoGroup means there is no such Group, or the User isn't a Member of it:
// the two are not told apart, so Groups don't reveal that they exist.
var ErrNoGroup = errors.New("app: no such group")

// CreateGroup creates a Group named name with u as its only Member.
//
// It returns ErrInvalidGroupName when the name isn't valid.
func (a *App) CreateGroup(ctx context.Context, u User, name string) (Group, error) {
	name, ok := groupName(name)
	if !ok {
		return Group{}, ErrInvalidGroupName
	}
	g := Group{Name: name, Members: 1}
	now := a.clock.Now()
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO groups (name, created_at) VALUES ($1, $2) RETURNING id`, name, now,
		).Scan(&g.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO memberships (group_id, user_id, joined_at) VALUES ($1, $2, $3)`, g.ID, u.ID, now)
		return err
	})
	if err != nil {
		return Group{}, fmt.Errorf("create group: %w", err)
	}
	return g, nil
}

// Groups returns the Groups u is a Member of, by name.
func (a *App) Groups(ctx context.Context, u User) ([]Group, error) {
	rows, err := a.db.Query(ctx, `
		SELECT g.id, g.name,
			(SELECT count(*) FROM memberships o WHERE o.group_id = g.id AND o.left_at IS NULL)
		FROM groups g JOIN memberships m ON m.group_id = g.id
		WHERE m.user_id = $1 AND m.left_at IS NULL
		ORDER BY lower(g.name), g.id`, u.ID)
	if err != nil {
		return nil, fmt.Errorf("groups: %w", err)
	}
	return pgx.CollectRows(rows, scanGroup)
}

// Group returns Group id, of which u must be a Member.
//
// It returns ErrNoGroup when there is no such Group or u isn't a Member.
func (a *App) Group(ctx context.Context, u User, id int64) (Group, error) {
	rows, err := a.db.Query(ctx, `
		SELECT g.id, g.name,
			(SELECT count(*) FROM memberships o WHERE o.group_id = g.id AND o.left_at IS NULL)
		FROM groups g JOIN memberships m ON m.group_id = g.id
		WHERE g.id = $1 AND m.user_id = $2 AND m.left_at IS NULL`, id, u.ID)
	if err != nil {
		return Group{}, fmt.Errorf("group: %w", err)
	}
	g, err := pgx.CollectExactlyOneRow(rows, scanGroup)
	if errors.Is(err, pgx.ErrNoRows) {
		return Group{}, ErrNoGroup
	}
	if err != nil {
		return Group{}, fmt.Errorf("group: %w", err)
	}
	return g, nil
}

// Members returns the current Members of Group id, of which u must be a
// Member, in the order they joined.
//
// It returns ErrNoGroup when there is no such Group or u isn't a Member.
func (a *App) Members(ctx context.Context, u User, id int64) ([]Member, error) {
	if _, err := a.Group(ctx, u, id); err != nil {
		return nil, err
	}
	rows, err := a.db.Query(ctx, `
		SELECT u.username, m.joined_at FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = $1 AND m.left_at IS NULL
		ORDER BY m.joined_at, lower(u.username)`, id)
	if err != nil {
		return nil, fmt.Errorf("members: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Member, error) {
		var m Member
		err := row.Scan(&m.Username, &m.JoinedAt)
		return m, err
	})
}

// RenameGroup renames Group id, of which u must be a Member.
//
// It returns ErrNoGroup when there is no such Group or u isn't a Member, and
// ErrInvalidGroupName when the name isn't valid.
func (a *App) RenameGroup(ctx context.Context, u User, id int64, name string) error {
	name, ok := groupName(name)
	if !ok {
		return ErrInvalidGroupName
	}
	if _, err := a.Group(ctx, u, id); err != nil {
		return err
	}
	if _, err := a.db.Exec(ctx, `UPDATE groups SET name = $1 WHERE id = $2`, name, id); err != nil {
		return fmt.Errorf("rename group: %w", err)
	}
	return nil
}

// LeaveGroup makes u a former Member of Group id. When the last Member
// leaves, the Group is deleted along with its Entries.
//
// It returns ErrNoGroup when there is no such Group or u isn't a Member.
func (a *App) LeaveGroup(ctx context.Context, u User, id int64) error {
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE memberships SET left_at = $3 WHERE group_id = $1 AND user_id = $2 AND left_at IS NULL`,
			id, u.ID, a.clock.Now())
		if err != nil {
			return fmt.Errorf("leave group: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNoGroup
		}
		_, err = tx.Exec(ctx, `
			DELETE FROM groups WHERE id = $1 AND NOT EXISTS (
				SELECT 1 FROM memberships WHERE group_id = $1 AND left_at IS NULL)`, id)
		if err != nil {
			return fmt.Errorf("delete left group: %w", err)
		}
		return nil
	})
}

// joinGroup makes u a Member of Group id, or a Member again when they left
// it; their earlier membership is kept, so they pick up where they were.
func joinGroup(ctx context.Context, tx pgx.Tx, u User, id int64, now time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO memberships (group_id, user_id, joined_at) VALUES ($1, $2, $3)
		ON CONFLICT (group_id, user_id) DO UPDATE SET left_at = NULL`, id, u.ID, now)
	if err != nil {
		return fmt.Errorf("join group: %w", err)
	}
	return nil
}

func scanGroup(row pgx.CollectableRow) (Group, error) {
	var g Group
	err := row.Scan(&g.ID, &g.Name, &g.Members)
	return g, err
}

// groupName returns name trimmed, and whether it is a valid Group name.
func groupName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	return name, n >= 1 && n <= maxGroupName && !strings.ContainsFunc(name, unicode.IsControl)
}
