.PHONY: dev dev-backend dev-frontend build build-backend build-frontend test test-backend test-frontend tidy install compose-dev compose-dev-down compose-prod compose-prod-down docs-api docs-api-serve docs-api-lint sqlc

install:
	cd backend && go mod tidy
	cd frontend && npm install

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

build: build-backend build-frontend

build-backend:
	cd backend && go build -o bin/server ./cmd/server

build-frontend:
	cd frontend && npm run build

test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && npm test --if-present

tidy:
	cd backend && go mod tidy

compose-dev:
	docker compose -f docker-compose.dev.yml up --build

compose-dev-down:
	docker compose -f docker-compose.dev.yml down

compose-prod:
	docker compose -f docker-compose.prod.yml up --build -d

compose-prod-down:
	docker compose -f docker-compose.prod.yml down

docs-api:
	npx --yes @redocly/cli@latest build-docs docs/openapi.yaml -o docs/api.html

docs-api-serve:
	npx --yes @redocly/cli@latest preview-docs docs/openapi.yaml

docs-api-lint:
	npx --yes @redocly/cli@latest lint docs/openapi.yaml

sqlc:
	cd backend && sqlc generate
