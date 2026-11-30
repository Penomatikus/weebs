// Package testdb gives each test its own migrated Postgres database.
//
// By default it starts one throwaway Postgres container per test binary
// (Docker required). Set WEEBS_TEST_DATABASE_URL to an existing server's
// admin URL to use that instead, e.g. in CI.
package testdb

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Penomatikus/weebs/internal/db"
)

const image = "postgres:18-alpine"

var (
	adminOnce sync.Once
	adminURL  string
	adminErr  error
	counter   atomic.Int64
)

// New creates an empty, fully migrated database for t and drops it when t ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	adminOnce.Do(func() { adminURL, adminErr = startServer(ctx) })
	if adminErr != nil {
		t.Fatalf("testdb: %v", adminErr)
	}

	name := fmt.Sprintf("test_%d_%d", os.Getpid(), counter.Add(1))
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("testdb: connect: %v", err)
	}
	defer admin.Close(ctx)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("testdb: create database: %v", err)
	}

	pool, err := db.Open(ctx, withDatabase(adminURL, name))
	if err != nil {
		t.Fatalf("testdb: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if c, err := pgx.Connect(ctx, adminURL); err == nil {
			_, _ = c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
			_ = c.Close(ctx)
		}
	})

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("testdb: %v", err)
	}
	return pool
}

func startServer(ctx context.Context) (string, error) {
	if u := os.Getenv("WEEBS_TEST_DATABASE_URL"); u != "" {
		return u, nil
	}
	c, err := postgres.Run(ctx, image,
		postgres.WithDatabase("postgres"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return "", fmt.Errorf("start postgres container: %w", err)
	}
	// The container is removed by testcontainers' reaper when the test binary exits.
	return c.ConnectionString(ctx, "sslmode=disable")
}

func withDatabase(raw, name string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.Path = "/" + name
	return u.String()
}
