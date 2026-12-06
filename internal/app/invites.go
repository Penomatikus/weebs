package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// InviteLifetime is how long an Invite Link can be used.
const InviteLifetime = 7 * 24 * time.Hour

// minPasswordLength is how many characters a password needs at least.
const minPasswordLength = 10

// usernamePattern is what a Username may look like: 3 to 20 letters,
// digits, "_" and "-".
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

// Invite is a newly created Invite Link.
type Invite struct {
	// Token is the secret part of the link. weebs only stores a hash of it,
	// so it can't be shown again later.
	Token string
	// GroupID is the Group the link lets someone join; 0 when it only lets
	// someone sign up.
	GroupID int64
	// ExpiresAt is when the link stops working.
	ExpiresAt time.Time
}

// InviteDetails is what an Invite Link offers, shown before it is used.
type InviteDetails struct {
	// InvitedBy is the Username of who created the link.
	InvitedBy string
	// GroupID and GroupName are the Group the link joins; 0 and "" when it
	// only lets someone sign up.
	GroupID   int64
	GroupName string
	// ExpiresAt is when the link stops working.
	ExpiresAt time.Time
}

// ErrInvalidInvite means an Invite Link is unknown, used or expired.
var ErrInvalidInvite = errors.New("app: invalid invite link")

// ErrNotAGroupInvite means a signed-in User tried to accept an Invite Link
// that only lets someone sign up, which they already have.
var ErrNotAGroupInvite = errors.New("app: invite link is not for a group")

// ErrAlreadyMember means the User already belongs to the Group an Invite Link
// is for. The link stays unused.
var ErrAlreadyMember = errors.New("app: already a member")

// ErrInvalidUsername means a Username isn't 3 to 20 letters, digits, "_"
// or "-".
var ErrInvalidUsername = errors.New("app: invalid username")

// ErrInvalidEmail means an email address doesn't look like one.
var ErrInvalidEmail = errors.New("app: invalid email address")

// ErrInvalidPassword means a password is shorter than minPasswordLength.
var ErrInvalidPassword = errors.New("app: password too short")

// CreateInvite creates an Invite Link for one person, valid for a week. With
// a groupID other than 0 it joins that Group, of which u must be a Member;
// otherwise it only lets someone sign up.
//
// It returns ErrNoGroup when there is no such Group or u isn't a Member.
func (a *App) CreateInvite(ctx context.Context, u User, groupID int64) (Invite, error) {
	if groupID != 0 {
		if _, err := a.Group(ctx, u, groupID); err != nil {
			return Invite{}, err
		}
	}
	token, err := newToken()
	if err != nil {
		return Invite{}, err
	}
	now := a.clock.Now()
	inv := Invite{Token: token, GroupID: groupID, ExpiresAt: now.Add(InviteLifetime)}
	_, err = a.db.Exec(ctx, `
		INSERT INTO invites (token_hash, created_by, group_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)`,
		hashToken(token), u.ID, nullID(groupID), now, inv.ExpiresAt)
	if err != nil {
		return Invite{}, fmt.Errorf("create invite: %w", err)
	}
	return inv, nil
}

// InviteDetails returns what the Invite Link with token offers. Anyone with
// the link may see it, signed in or not.
//
// It returns ErrInvalidInvite when the link is unknown, used or expired.
func (a *App) InviteDetails(ctx context.Context, token string) (InviteDetails, error) {
	var d InviteDetails
	var groupID *int64
	var groupName *string
	err := a.db.QueryRow(ctx, `
		SELECT u.username, i.group_id, g.name, i.expires_at
		FROM invites i JOIN users u ON u.id = i.created_by LEFT JOIN groups g ON g.id = i.group_id
		WHERE i.token_hash = $1 AND i.used_at IS NULL AND i.expires_at > $2`,
		hashToken(token), a.clock.Now(),
	).Scan(&d.InvitedBy, &groupID, &groupName, &d.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return InviteDetails{}, ErrInvalidInvite
	}
	if err != nil {
		return InviteDetails{}, fmt.Errorf("invite: %w", err)
	}
	if groupID != nil && groupName != nil {
		d.GroupID, d.GroupName = *groupID, *groupName
	}
	return d, nil
}

// AcceptInvite makes u a Member of the Group the Invite Link with token is
// for, using up the link, and returns the Group's id. A former Member picks
// up where they left.
//
// It returns ErrInvalidInvite when the link is unknown, used or expired,
// ErrNotAGroupInvite when it only lets someone sign up, and ErrAlreadyMember
// when u already belongs to the Group; in the last two cases the link stays
// unused.
func (a *App) AcceptInvite(ctx context.Context, u User, token string) (int64, error) {
	d, err := a.InviteDetails(ctx, token)
	if err != nil {
		return 0, err
	}
	if d.GroupID == 0 {
		return 0, ErrNotAGroupInvite
	}
	if _, err := a.Group(ctx, u, d.GroupID); err == nil {
		return 0, ErrAlreadyMember
	}
	var groupID int64
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		id, err := a.claimInvite(ctx, tx, token)
		if err != nil {
			return err
		}
		groupID = id
		return joinGroup(ctx, tx, u, id, a.clock.Now())
	})
	if err != nil {
		return 0, err
	}
	return groupID, nil
}

// SignUp creates a User through the Invite Link with token, using it up,
// makes them a Member of its Group if it is for one, and signs them in on
// this device.
//
// It returns ErrInvalidInvite when the link is unknown, used or expired;
// ErrInvalidUsername, ErrInvalidEmail or ErrInvalidPassword when those break
// the sign-up rules; and ErrUsernameTaken or ErrEmailTaken when another User
// has them. The link stays unused unless sign-up succeeds.
func (a *App) SignUp(ctx context.Context, token, username, email, password string) (Session, error) {
	email = strings.TrimSpace(email)
	switch {
	case !usernamePattern.MatchString(username):
		return Session{}, ErrInvalidUsername
	case !validEmail(email):
		return Session{}, ErrInvalidEmail
	case utf8.RuneCountInString(password) < minPasswordLength:
		return Session{}, ErrInvalidPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, fmt.Errorf("hash password: %w", err)
	}
	var u User
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		groupID, err := a.claimInvite(ctx, tx, token)
		if err != nil {
			return err
		}
		if u, err = insertUser(ctx, tx, username, email, hash, a.clock.Now()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE invites SET used_by = $2 WHERE token_hash = $1`, hashToken(token), u.ID); err != nil {
			return err
		}
		if groupID != 0 {
			return joinGroup(ctx, tx, u, groupID, a.clock.Now())
		}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return a.startSession(ctx, u)
}

// claimInvite uses up the Invite Link with token and returns the id of the
// Group it is for, 0 when none. Two people can't both claim the same link.
func (a *App) claimInvite(ctx context.Context, tx pgx.Tx, token string) (int64, error) {
	var groupID *int64
	err := tx.QueryRow(ctx, `
		UPDATE invites SET used_at = $2
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > $2
		RETURNING group_id`, hashToken(token), a.clock.Now(),
	).Scan(&groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInvalidInvite
	}
	if err != nil {
		return 0, fmt.Errorf("claim invite: %w", err)
	}
	if groupID == nil {
		return 0, nil
	}
	return *groupID, nil
}

// validEmail reports whether email looks like an email address: something,
// "@", something with a dot, no spaces.
func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	return ok && local != "" && strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".") && !strings.ContainsAny(email, " \t\r\n") && len(email) <= 254
}

// nullID is id for the database, NULL when it is 0.
func nullID(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}
