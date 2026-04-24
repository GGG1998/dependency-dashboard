# ADR-0004: Debian bookworm-slim as backend container base

* Status: accepted
* Date: 2026-04-23
* Deciders: gabrieldomanowski

## Context and Problem Statement

The backend is a Go service that uses `github.com/mattn/go-sqlite3` for persistence. That driver is a CGO wrapper around the SQLite C library, so the backend must be compiled with `CGO_ENABLED=1` and dynamically links against a C standard library. We need to pick a container base image for both the build stage and the runtime stage in `backend/Dockerfile` that supports this toolchain, stays small, and is operationally sane (init process, CA certificates, non-root user).

## Decision Drivers

* `mattn/go-sqlite3` requires CGO → runtime needs a libc compatible with the one used at build time.
* Build image and runtime image must share the same libc/ABI to avoid `GLIBC_2.XX not found` at startup.
* Need `ca-certificates` (outbound HTTPS) and an init/reaper (`tini`) for proper signal handling at PID 1.
* Prefer a small, well-maintained, security-patched base with predictable release cadence.
* Avoid rebuilding the SQLite dependency from scratch or swapping drivers just to satisfy the base image choice.

## Considered Options

* **`debian:bookworm-slim`** — glibc-based, matches the `golang:1.26-bookworm` build image, apt-installable `tini`/`ca-certificates`.
* **`alpine`** — musl-based, smallest footprint, but incompatible with a glibc-built CGO binary without a full musl rebuild.
* **`gcr.io/distroless/base`** — glibc, minimal attack surface, but no shell and no `tini` out of the box.
* **`scratch`** — empty image, smallest possible, but has no libc so a CGO binary cannot run.

## Decision Outcome

Chosen option: **`debian:bookworm-slim`** for the runtime stage, paired with `golang:1.26-bookworm` for the build stage. This keeps the glibc version identical across stages, lets the CGO-linked `mattn/go-sqlite3` binary run without special flags, and provides `tini` and `ca-certificates` via standard apt packages. The ~30 MB size penalty versus Alpine/distroless is an acceptable trade-off for the avoided complexity of a musl rebuild or a distroless base without an init process.

### Positive Consequences

* CGO binary works with zero extra build flags or static-linking gymnastics.
* Shared libc between build and runtime eliminates a whole class of ABI issues.
* `tini` as PID 1 gives correct SIGTERM forwarding and zombie reaping for graceful shutdown.
* `ca-certificates` available via apt makes outbound HTTPS calls "just work".
* Debian's security update cadence is well understood.

### Negative Consequences

* Final image is ~30 MB, larger than Alpine (~5 MB) or distroless-static.
* Larger attack surface than distroless (has shell, apt, etc.).
* Locked to glibc — if we later switch to a pure-Go SQLite driver, the base choice should be revisited.

## Pros and Cons of the Options

### `debian:bookworm-slim`

* Good, because glibc matches the `golang:1.26-bookworm` build image exactly.
* Good, because `tini` and `ca-certificates` are one `apt-get install` away.
* Good, because Debian security updates are reliable and well documented.
* Bad, because ~30 MB is not the smallest option on the table.
* Bad, because it includes tooling (shell, apt) that distroless omits.

### `alpine`

* Good, because tiny (~5 MB) and security-focused.
* Good, because `tini` and `ca-certificates` available via apk.
* Bad, because musl libc is incompatible with a glibc-built binary — would require rebuilding `mattn/go-sqlite3` against musl (extra build-time deps, occasional subtle runtime differences in DNS/timezone/TLS).
* Bad, because mixing `golang:bookworm` build with Alpine runtime is a known foot-gun.

### `gcr.io/distroless/base`

* Good, because minimal attack surface and glibc-based.
* Good, because designed exactly for compiled binaries.
* Bad, because no shell → harder to debug inside the container.
* Bad, because no `tini`/init → PID 1 signal handling must be built into the Go binary or accepted as a limitation.
* Bad, because package installation is not possible — any additional runtime dep must be copied in manually.

### `scratch`

* Good, because smallest possible image and zero attack surface beyond the binary.
* Bad, because no libc → a CGO binary cannot run at all.
* Bad, because no CA bundle, no timezone data, no `/etc/passwd` for non-root user — all must be added by hand.
* Bad, because only viable if we drop CGO entirely (e.g., switch to `modernc.org/sqlite`).

## Links

* [Template] [docs/adr/template.md](template.md)
* [Driver] `github.com/mattn/go-sqlite3` — https://github.com/mattn/go-sqlite3 (CGO required)
* [Alternative driver, future] `modernc.org/sqlite` — pure-Go SQLite, would unblock `scratch`/`distroless-static`
* [Base image] https://hub.docker.com/_/debian
