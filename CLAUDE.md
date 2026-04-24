# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

All top-level workflows are wrapped in the root `Makefile`:

- `make install` — `go mod tidy` + `npm install`
- `make dev-backend` — runs the Go API on `:8080` (`go run ./cmd/server`)
- `make dev-frontend` — runs Vite dev server on `:5173`
- `make build` — builds `backend/bin/server` and `frontend/dist`
- `make test` — runs `go test ./...` and `npm test --if-present`
- `make tidy` — `go mod tidy`

Single-target commands (when you don't want the whole suite):

- Single Go test: `cd backend && go test ./internal/<pkg> -run TestName -v`
- Frontend lint: `cd frontend && npm run lint` (ESLint flat config in `eslint.config.js`)
- Frontend typecheck/build: `cd frontend && npm run build` (runs `tsc -b` then `vite build`)

Prerequisites: Go 1.26+, Node 25+, and a C toolchain (CGO is required by `mattn/go-sqlite3`).

## Architecture

Monorepo with two independent apps that talk over HTTP during dev via a Vite proxy (`/api/*` → `:8080`, see `frontend/vite.config.ts`).

### Backend (`backend/`)

Go 1.26 module `github.com/gabrieldomanowski/dependency-dashboard/backend`. Entry point `cmd/server/main.go` wires three concerns in order:

1. `internal/config` — env-driven config (`PORT`, `DB_PATH`) with string fallbacks.
2. `internal/db` — opens SQLite with `?_journal=WAL&_foreign_keys=on` and applies migrations. Migrations are **embedded via `//go:embed migrations/*.sql`**, tracked in a `schema_migrations` table, and applied in lexical filename order inside a transaction. Add new migrations as `NNNN_description.sql` under `backend/internal/db/migrations/` — do not edit already-applied files.
3. `internal/http` — chi router with `RequestID`/`Logger`/`Recoverer` middleware and a CORS policy hard-coded to `http://localhost:5173`. Routes are namespaced under `/api`, with versioned resources mounted under `/api/v1`. `/api/health` returns `{"status":"ok"}`. New resource routers should be mounted inside the `r.Route("/v1", ...)` block in `router.go`; `NewRouter` currently accepts `*sql.DB` for handler injection (parameter is present but unused — pass it through to resource sub-routers).

### Frontend (`frontend/`)

Vite + React 19 + TypeScript + Tailwind v3. API calls go to `/api/...` (relative) so the same code works in dev (via proxy) and prod (when served behind the backend). Shared fetch helpers belong in `src/lib/api.ts`.

### Architecture decisions

ADRs live in `docs/adr/` using the MADR-style template at `docs/adr/template.md`. Existing decisions: chi router (001), serving the frontend from the backend binary (002), caching (003). When making non-trivial architectural changes, add a new numbered ADR rather than mutating existing ones.

## Conventions

- `.editorconfig` enforces LF, final newline, trim trailing whitespace, 2-space indent (tabs for Go and Makefile).
- Env files: `backend/.env` and `frontend/.env` (copy from `*.env.example`). `.env*` is gitignored.
- SQLite DB files (`*.db`, `*-wal`, `*-shm`, `*-journal`) are gitignored; default path is `./data.db` relative to the backend working dir.
