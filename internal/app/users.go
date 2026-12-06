package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

// SessionLifetime is how long a sign-in lasts on a device.
const SessionLifetime = 30 * 24 * time.Hour

// User is a person with an account in weebs.
type User struct {
	// ID is weebs' id for the User.
	ID int64
	// Username is the unique name other Users see the User by.
	Username string
}

// Session is one device a User is signed in on.
type Session struct {
	// Token is the secret the device presents to act as User. weebs only
	// stores a hash of it, so it can't be looked up again later.
	Token string
	// User is who is signed in.
	User User
	// ExpiresAt is when the device is signed out unless it signs in again.
	ExpiresAt time.Time
}

// ErrWrongCredentials means no User has that Username or email address, or
// the password doesn't match. The two cases are not told apart, so sign-in
// doesn't reveal who has an account.
var ErrWrongCredentials = errors.New("app: wrong username, email or password")

// ErrNotSignedIn means a session token is unknown, expired or signed out.
var ErrNotSignedIn = errors.New("app: not signed in")

// ErrUsernameTaken means another User already has the Username, ignoring
// case.
var ErrUsernameTaken = errors.New("app: username is taken")

// ErrEmailTaken means another User already has the email address, ignoring
// case.
var ErrEmailTaken = errors.New("app: email address already has an account")

// CreateUser creates a User directly, without an Invite Link or the sign-up
// rules for Usernames and passwords. It is for seeding accounts, such as the
// local admin of dev builds, and for tests; the HTTP API doesn't offer it.
//
// It returns ErrUsernameTaken or ErrEmailTaken when another User has the
// same Username or email address.
func (a *App) CreateUser(ctx context.Context, username, email, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	return insertUser(ctx, a.db, username, email, hash, a.clock.Now())
}

// querier runs SQL: the pool, or a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// insertUser stores a new User with the given password hash.
//
// It returns ErrUsernameTaken or ErrEmailTaken when another User has the
// same Username or email address.
func insertUser(ctx context.Context, q querier, username, email string, hash []byte, now time.Time) (User, error) {
	u := User{Username: username}
	err := q.QueryRow(ctx,
		`INSERT INTO users (username, email, password_hash, created_at)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		username, email, hash, now,
	).Scan(&u.ID)
	if err != nil {
		return User{}, takenError(err)
	}
	return u, nil
}

// takenError turns a unique violation on users into ErrUsernameTaken or
// ErrEmailTaken and wraps anything else.
func takenError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_username_key":
			return ErrUsernameTaken
		case "users_email_key":
			return ErrEmailTaken
		}
	}
	return fmt.Errorf("create user: %w", err)
}

// SignIn signs a device in as the User whose Username or email address is
// login, ignoring case, and returns the new Session. Other devices stay
// signed in.
//
// It returns ErrWrongCredentials when login or password is wrong.
func (a *App) SignIn(ctx context.Context, login, password string) (Session, error) {
	u, hash, err := a.findLogin(ctx, login)
	if errors.Is(err, pgx.ErrNoRows) {
		// Spend as long as a real check would, so response times don't
		// reveal whether an account exists.
		_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte(password))
		return Session{}, ErrWrongCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("sign in: %w", err)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return Session{}, ErrWrongCredentials
	}
	return a.startSession(ctx, u)
}

// findLogin returns the User whose Username or email address is login,
// ignoring case, and their password hash. Usernames can't contain "@", so
// login can't match one User's Username and another's email address.
func (a *App) findLogin(ctx context.Context, login string) (User, []byte, error) {
	var u User
	var hash []byte
	err := a.db.QueryRow(ctx,
		`SELECT id, username, password_hash FROM users
		 WHERE lower(username) = lower($1) OR lower(email) = lower($1)`,
		login,
	).Scan(&u.ID, &u.Username, &hash)
	return u, hash, err
}

// startSession stores a new Session for u.
func (a *App) startSession(ctx context.Context, u User) (Session, error) {
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	now := a.clock.Now()
	s := Session{Token: token, User: u, ExpiresAt: now.Add(SessionLifetime)}
	_, err = a.db.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES ($1, $2, $3, $4)`,
		hashToken(token), u.ID, now, s.ExpiresAt,
	)
	if err != nil {
		return Session{}, fmt.Errorf("start session: %w", err)
	}
	return s, nil
}

// CurrentUser returns the User signed in with token.
//
// It returns ErrNotSignedIn when the token is unknown, expired or signed out.
func (a *App) CurrentUser(ctx context.Context, token string) (User, error) {
	var u User
	err := a.db.QueryRow(ctx,
		`SELECT u.id, u.username FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > $2`,
		hashToken(token), a.clock.Now(),
	).Scan(&u.ID, &u.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotSignedIn
	}
	if err != nil {
		return User{}, fmt.Errorf("current user: %w", err)
	}
	return u, nil
}

// SignOut signs out the device holding token. Signing out an unknown token
// does nothing.
func (a *App) SignOut(ctx context.Context, token string) error {
	if _, err := a.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(token)); err != nil {
		return fmt.Errorf("sign out: %w", err)
	}
	return nil
}

// newToken returns a random, URL-safe session token.
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// hashToken is how a session token is stored.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// dummyHash is a bcrypt hash of nothing in particular, checked against when
// a login matches no User.
var dummyHash = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
})
