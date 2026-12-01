//go:build dev

// This file is only compiled into local dev builds (`make api`, or
// `go run -tags dev`). The deploy build (`make build`) leaves it out, so the
// local admin account and its well-known password never reach production.

package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Penomatikus/weebs/internal/app"
)

// The local admin's credentials. Sign in with "admin" as the Username.
const (
	devAdminUsername = "admin"
	devAdminEmail    = "admin@localhost"
	devAdminPassword = "password"
)

func init() {
	devSetup = createDevAdmin
}

// createDevAdmin makes sure the local admin exists. The password breaks the
// sign-up rules on purpose; CreateUser doesn't apply them.
func createDevAdmin(ctx context.Context, a *app.App) error {
	_, err := a.CreateUser(ctx, devAdminUsername, devAdminEmail, devAdminPassword)
	if err != nil && !errors.Is(err, app.ErrUsernameTaken) {
		return err
	}
	slog.Warn("dev build: local admin account is enabled", "username", devAdminUsername, "password", devAdminPassword)
	return nil
}
