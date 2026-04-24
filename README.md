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

Services in both: `redis`, `backend`, `frontend`.

```sh
# Dev — Vite on :5173, Go on :8080, Redis on :6379. Source is bind-mounted.
make compose-dev

# Prod — nginx on :80 proxies /api to the backend container. Images are built multi-stage.
make compose-prod
```

Tear down with `make compose-dev-down` / `make compose-prod-down`. SQLite data persists in the `backend_data` volume; Redis in `redis_data`.

## Build

```sh
make build          # backend binary → backend/bin/server, frontend → frontend/dist
```

## Test

```sh
make test
```
