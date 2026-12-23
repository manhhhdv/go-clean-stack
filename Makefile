DATABASE_URL ?= postgres://app:app@localhost:5432/app?sslmode=disable
CURRENT_MODULE = $(shell sed -n 's/^module //p' backend/go.mod)

.PHONY: up db api web check test-db rename

up: ## Build and run everything at http://localhost:3000
	docker compose up --build

db: ## Start only PostgreSQL
	docker compose up -d --wait db

api: ## Run the API on :8080 (needs db)
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

web: ## Run the frontend with hot reload on :5173 (needs api)
	cd frontend && npm install && npm run dev

check: ## Everything CI checks, except the PostgreSQL tests
	@test -z "$$(gofmt -l backend)" || { gofmt -l backend; echo "run gofmt -w backend"; exit 1; }
	cd backend && go vet ./... && go test ./...
	cd frontend && npm run lint && npm test && npm run build

test-db: ## PostgreSQL tests, each in a temporary schema (needs db)
	cd backend && TEST_DATABASE_URL="$(DATABASE_URL)" go test -count=1 ./internal/adapter/postgres

rename: ## Set your Go module path: make rename MODULE=github.com/you/app/backend
	@test -n "$(MODULE)" || { echo "usage: make rename MODULE=github.com/you/app/backend"; exit 1; }
	find backend \( -name '*.go' -o -name go.mod \) -exec env OLD="$(CURRENT_MODULE)" NEW="$(MODULE)" perl -pi -e 's/\Q$$ENV{OLD}\E/$$ENV{NEW}/g' {} +
