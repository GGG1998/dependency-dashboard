# ADR-0000: Monorepo for backend and frontend

* Status: accepted
* Date: 2026-04-23
* Deciders: gabrieldomanowski

## Context and Problem Statement

The project consists of two deployable units — a Go + SQLite API (`backend/`) and a React + TypeScript + Vite SPA (`frontend/`) — that evolve together and share a single HTTP contract under `/api`. We need to decide whether to keep both in a single Git repository (monorepo) or split them into separate repositories (polyrepo).

## Decision Drivers

* Small team (effectively single-developer) and early-stage project — low overhead tolerance.
* Backend and frontend change together for most user-visible features (shared API contract).
* Need for atomic, reviewable changes that touch both sides in one commit/PR.
* Simple local dev experience (one clone, one `make install`, one `make dev-*`).
* No cross-project publishing (no shared npm/Go library to version independently).
* Plans for simple CI; no infrastructure for cross-repo orchestration.

## Considered Options

* **Monorepo** — single Git repo with `backend/` and `frontend/` as sibling directories, orchestrated by a root `Makefile`.
* **Polyrepo** — two Git repos (`dependency-dashboard-backend`, `dependency-dashboard-frontend`), each with its own CI and release cycle.

## Decision Outcome

Chosen option: **Monorepo** (plain, `Makefile`-orchestrated), because it gives atomic cross-stack changes, the simplest onboarding, and the lowest tooling overhead for a two-package project where both halves are always deployed together. Polyrepo would add coordination cost without any independent-release benefit at this stage.

### Positive Consequences

* API-contract changes land in a single PR covering backend handler, migration, and frontend caller — no cross-repo version dance.
* One clone, one set of ADRs, one issue tracker, one CI pipeline.
* Root `Makefile` is the single source of truth for dev/build/test commands.
* `docs/adr/` captures decisions for the whole system in one place.

### Negative Consequences

* Go and Node toolchains must both be installed to work on either side (acceptable: full-stack work is the norm here).
* CI must be path-aware to avoid rebuilding/retesting everything on every change (mitigated with per-directory filters when needed).
* A single `main` branch couples release cadence — fine today, would need revisiting if the two apps gain independent deploy lifecycles.

## Pros and Cons of the Options

### Monorepo (plain, Makefile)

* Good, because atomic changes across backend and frontend.
* Good, because zero extra tooling beyond `make`, `go`, and `npm`.
* Good, because a single place for docs, ADRs, and issues.
* Bad, because CI needs path filters to stay fast as the repo grows.
* Bad, because contributors need both Go and Node toolchains locally.

### Polyrepo

* Good, because clean separation of CI and access control per service.
* Good, because each side can be released entirely on its own cadence.
* Bad, because a full-stack feature requires two coordinated PRs and a versioning story for the API contract.
* Bad, because duplicated configuration (CI, linters, issue templates, ADR structure).
* Bad, because overkill for one developer and two tightly coupled apps.

## Links

* [Template] [docs/adr/template.md](template.md)
* [Related] [ADR-0002: Serve frontend from backend binary](002-serve-frontend.md)
