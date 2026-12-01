# weebs

A tracker for groups of friends who watch anime together. What it does is described in [docs/spec.md](docs/spec.md), in the language of [GLOSSARY.md](GLOSSARY.md); the bigger decisions are in [docs/adr/](docs/adr/).

## Development

Needs Go, Node 22 and Docker.

```sh
make db        # Postgres in Docker, on localhost:54320
make api       # Go API on :8484
make web-dev   # SvelteKit dev server, proxies /api to the Go API
make test      # all tests (Go tests start their own Postgres container)
make build     # bin/weebs with the frontend embedded
```

The server reads these environment variables:

| Variable       | Default | Meaning                                  |
| -------------- | ------- | ---------------------------------------- |
| `DATABASE_URL` | none    | Postgres connection URL (required)       |
| `WEEBS_ADDR`   | `:8484` | Address the HTTP server listens on       |

`WEEBS_TMDB_TOKEN` (TMDB API Read Access Token) goes in the git-ignored `.env`; for now only `make record-tmdb` reads it.

The Makefile sets `DATABASE_URL` to the local Docker database.
