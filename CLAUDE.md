# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Stack and commands

Go JSON API + SvelteKit SPA (`web/`) + Postgres, shipped as one binary to a VPS (ADR-0004). The `Makefile` lists every command; the ones that matter most:

- `make test`: all tests. Go tests start a throwaway Postgres container, so Docker must be running; or set `WEEBS_TEST_DATABASE_URL` to an existing server's admin URL.
- Single Go test: `go test ./internal/httpapi -run TestHealth`. Single frontend test: `cd web && npx vitest run src/lib/api.spec.ts`.
- `make lint` before committing.
- Dev: `make db`, `make api` (Go on :8484), `make web-dev` (Vite, proxies `/api` to :8484). Dev Postgres is on host port 54320: 5432, 5433 and 8080 are taken by other projects on this machine.

Gotchas:
- The frontend is only embedded with `-tags frontend` (`make build`); a plain `go build` serves `/api` only.
- In `web/`, import from `#lib` with the file extension: `#lib/api.ts`.
- Migrations are goose SQL files in `internal/db/migrations/`, applied on startup and by `testdb.New`.

## Architecture

Two test seams (issue #2, "Implementation Decisions"); everything else is internal and free to restructure:

1. **App API** (`internal/app`): the single public interface, every behaviour reachable through it acting as a given User. It touches the outside world only through ports, each faked in tests: Clock (`internal/clock`), the primary and secondary Catalogue (Kitsu and TMDB; fakes in `internal/catalogue/catalogtest`, serving recorded fixtures), and later Notifier. `internal/httpapi` is a thin JSON transport over it with no behaviour of its own.
2. **Title Builder**: pure function from Kitsu entries + TMDB data to a Title, tested table-style on recorded fixtures (`internal/catalogue/catalogtest/fixtures`, recorded with `tools/recordkitsu` and `make record-tmdb`).

Tests drive a seam and assert on what a User would observe; they never inspect database rows or internals. App API tests use a real database via `testdb.New(t)` and advance a `clock.Fake` for time-dependent behaviour.

## Agent skills

### Issue tracker

Issues are tracked in GitHub Issues on `Penomatikus/weebs` (via the `gh` CLI). See `docs/agents/issue-tracker.md`.

### Triage labels

Default label names: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

### Product spec

How weebs behaves (search, Catalogue rules, Refresh, notifications, UI decisions) is in `docs/spec.md`, written in glossary terms. Read it before working on a feature and update it when behaviour changes.
