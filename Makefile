# Local development defaults; they match compose.yaml.
DATABASE_URL ?= postgres://weebs:weebs@localhost:54320/weebs?sslmode=disable
export DATABASE_URL

.PHONY: db api web-dev web build test test-go test-web lint record-tmdb

db: ## Start the local Postgres
	docker compose up -d --wait db

api: ## Run a local dev build of the Go API on :8484 (needs `make db`); sign in as admin / password
	set -a && { [ ! -f .env ] || . ./.env; } && set +a && go run -tags dev ./cmd/weebs

web-dev: ## Run the SvelteKit dev server, proxying /api to :8484
	cd web && npm run dev

web: ## Build the frontend into web/build
	cd web && npm ci && npm run build

build: web ## Build the deploy binary bin/weebs with the frontend embedded (no dev admin)
	go build -tags frontend -o bin/weebs ./cmd/weebs

test: test-go test-web ## Run all tests

test-go: ## Go tests (starts a Postgres container via Docker)
	go test ./...

test-web: ## Type-check and unit-test the frontend
	cd web && npm run check && npm test

lint: ## go vet, gofmt, prettier and eslint
	go vet ./...
	go vet -tags dev ./...
	test -z "$$(gofmt -l . | grep -v '^web/node_modules/')"
	cd web && npm run lint

record-tmdb: ## Record a TMDB fixture: make record-tmdb QUERY="Sousou no Frieren" DATE=2023-09-29 OUT=path.json [MOVIE=1]
	set -a && . ./.env && set +a && go run ./tools/recordtmdb -query "$(QUERY)" -date "$(DATE)" $(if $(MOVIE),-movie) -o "$(OUT)"
