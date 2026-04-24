# syntax=docker/dockerfile:1.7

# --- Build stage -----------------------------------------------------------
FROM golang:1.26-bookworm AS build

WORKDIR /src

# CGO is required by mattn/go-sqlite3.
ENV CGO_ENABLED=1 GOOS=linux

# Cache deps first.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy sources.
COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# --- Runtime stage ---------------------------------------------------------
FROM debian:bookworm-slim AS runtime

RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tini \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --home-dir /app app \
 && mkdir -p /app/data \
 && chown -R app:app /app

WORKDIR /app
COPY --from=build /out/server /app/server

USER app
EXPOSE 8080
ENV PORT=8080 DB_PATH=/app/data/data.db

ENTRYPOINT ["/usr/bin/tini", "--"]
CMD ["/app/server"]
