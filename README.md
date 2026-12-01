# weebs

A tracker for groups of friends who watch anime together. What it does is described in [docs/spec.md](docs/spec.md), in the language of [GLOSSARY.md](GLOSSARY.md); the bigger decisions are in [docs/adr/](docs/adr/).

## Development

Needs Go, Node 22 and Docker.

```sh
make db        # Postgres in Docker, on localhost:54320
make api       # local dev build of the Go API on :8484
make web-dev   # SvelteKit dev server, proxies /api to the Go API
make test      # all tests (Go tests start their own Postgres container)
make build     # deploy binary bin/weebs with the frontend embedded
```

To try it out, run `make db`, `make api` and `make web-dev`, open the URL Vite prints and sign in as **admin** / **password**. That account only exists in local dev builds: `make api` compiles with `-tags dev`, which adds `cmd/weebs/dev.go` to create it on startup. The deploy binary from `make build` is built without that tag, so it contains no trace of the account (a test in `cmd/weebs` checks this). Never deploy a binary built with `-tags dev`.

For editor support of `dev.go`, add `-tags=dev` to gopls' `buildFlags`.

The server reads these environment variables:

| Variable           | Default | Meaning                                                              |
| ------------------ | ------- | -------------------------------------------------------------------- |
| `DATABASE_URL`     | none    | Postgres connection URL (required)                                   |
| `WEEBS_ADDR`       | `:8484` | Address the HTTP server listens on                                   |
| `WEEBS_TMDB_TOKEN` | none    | TMDB API Read Access Token; without it, Titles come from Kitsu alone |

Locally, put `WEEBS_TMDB_TOKEN` in the git-ignored `.env` at the repo root: `make api` and `make record-tmdb` load it.

The Makefile sets `DATABASE_URL` to the local Docker database.
