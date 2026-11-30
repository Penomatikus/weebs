# Go JSON API, SvelteKit frontend and Postgres on a single VPS

The backend is written in Go and exposes the App API as a JSON API over HTTP, backed by PostgreSQL. The frontend is a separate SvelteKit app built as static files (adapter-static) and embedded in the Go binary, so weebs ships as one binary. It runs on a small VPS (Hetzner or similar) next to Postgres, with Caddy in front for HTTPS and nightly `pg_dump` backups copied off the machine. Go's interfaces fit the Catalogue, Clock and Notifier ports and its table-driven tests fit the Title Builder. A separate SvelteKit app gives a more interactive UI than server-rendered pages, and serving it from the Go binary keeps it to one deploy. For a hobby project used by a handful of friends, a VPS is far cheaper than a managed platform; the cost is that we look after the server ourselves (OS updates, backups).

## Considered Options

- **Go rendering the pages with templ and htmx**: one language and one codebase, but a less interactive UI. We chose a separate frontend despite having to keep two codebases in step.
- **Next.js**: needs its own Node server next to the Go API (two deploys), and its server features would mostly repeat what the Go API already does.
- **Fly.io**: no servers to look after and simple deploys, but it no longer has a free tier, and managed Postgres there would cost more than the app itself. Its cheaper Postgres still leaves backups and upgrades to us.

## Consequences

- The App API's JSON contract is shared by two codebases in two languages, so its request and response types must be kept in sync between Go and TypeScript.
- Push notifications need a service worker and web app manifest in the SvelteKit app, plus Web Push (VAPID) on the Go side.
- The weekly Refresh runs inside the Go process on a timer rather than as a separate job runner.
- A deploy is: build the binary with the frontend embedded, copy it to the VPS, run migrations, restart the service. This is simple to automate later with GitHub Actions over SSH.
- Backups and security updates are our job. Without the nightly off-site backup, losing the VPS loses every Group's history.
