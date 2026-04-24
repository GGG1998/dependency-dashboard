# dependency-dashboard

Monorepo with a Go + SQLite backend and a React + TypeScript + Tailwind + Vite frontend.

```
backend/   Go API (chi router, mattn/go-sqlite3, embedded migrations)
frontend/  Vite + React + TS + Tailwind v3
```

## Prerequisites

- Go 1.26+
- Node.js 25+
- A C toolchain (macOS: `xcode-select --install`) — required by `mattn/go-sqlite3` (CGO).
- [`sqlc`](https://sqlc.dev) — only needed when modifying SQL schema or queries (`brew install sqlc`, or see [install docs](https://docs.sqlc.dev/en/latest/overview/install.html)).

## Install

```sh
make install
```

## Develop (two terminals)

```sh
make dev-backend    # http://localhost:8080
make dev-frontend   # http://localhost:5173
```

The Vite dev server proxies `/api/*` → `http://localhost:8080`, so frontend code can call `/api/...` directly.

## Environment

Copy the example env files and adjust as needed:

```sh
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

## Docker Compose

Two stacks: `docker-compose.dev.yml` (hot-reload, source bind-mounted) and `docker-compose.prod.yml` (multi-stage built images, nginx in front).

Services in both: `backend`, `frontend`.

```sh
# Dev — Vite on :5173, Go on :8080. Source is bind-mounted.
make compose-dev

# Prod — nginx on :80 proxies /api to the backend container. Images are built multi-stage.
make compose-prod
```

Or invoke Compose directly (rebuilds images first):

```sh
docker-compose -f docker-compose.dev.yml up --build
docker-compose -f docker-compose.prod.yml up --build
```

Tear down with `make compose-dev-down` / `make compose-prod-down`. SQLite data persists in the `backend_data` volume.

## Build

```sh
make build          # backend binary → backend/bin/server, frontend → frontend/dist
```

## Database & sqlc

SQLite schema lives in `backend/internal/db/migrations/` as numbered `NNNN_*.sql` files — embedded into the backend binary at build time and applied automatically on startup. Add new migrations as new files; never edit ones that have already been applied.

Hand-written queries live in `backend/internal/dependencies/queries.sql`. [`sqlc`](https://sqlc.dev) generates typed Go bindings from those queries plus the migration schema into `backend/internal/dependencies/gen/` (committed to the repo). Config: `backend/sqlc.yaml`.

Regenerate after editing `queries.sql` or any migration file:

```sh
make sqlc
```

Install sqlc once (macOS): `brew install sqlc`. Other platforms: see the [install docs](https://docs.sqlc.dev/en/latest/overview/install.html).

## Searching & deps.dev lookup

The search box on the frontend first queries the local list (case-insensitive substring match on `name`). If nothing matches, it falls back to an on-demand deps.dev lookup via `GET /api/v1/dependencies/lookup` — but lookup requires the **full package name**, not a prefix.

Accepted inputs:

- `react` — exact name, uses the configured default ecosystem (`DEPSDEV_SYSTEM`, default `NPM`).
- `react@18.2.0` — exact name + version.
- `npm/lodash`, `go/github.com/gin-gonic/gin`, `pypi/requests` — `type/name` form, picks the ecosystem explicitly.
- `npm/react@18.2.0` — fully qualified.

Not supported — partial names won't resolve in deps.dev and the lookup will fail silently (the empty list stays on screen):

- `re`, `rea`, `reac` — prefixes are not expanded. Type the full package name.

Successful lookups are persisted to the local DB, so subsequent searches hit the cache and show the full row immediately.

## Test

```sh
make test
```
