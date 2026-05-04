BINARY     := mcp-tracker
IMAGE      := mcp-tracker
GO         := go
LDFLAGS    := -ldflags="-s -w"
COVERAGE   := coverage.out

.PHONY: all build build-migrate run test test-integration lint \
        migrate-up migrate-down \
        docker-build docker-up docker-down docker-logs \
        env clean help

## ── Build ────────────────────────────────────────────────────────────────────

all: build build-migrate

build:
	@mkdir -p bin
	$(GO) build $(LDFLAGS) -o bin/$(BINARY) ./cmd/api

build-migrate:
	@mkdir -p bin
	$(GO) build $(LDFLAGS) -o bin/migrate ./cmd/migrate

## ── Run ──────────────────────────────────────────────────────────────────────

run: build
	./bin/$(BINARY)

## ── Test ─────────────────────────────────────────────────────────────────────

test:
	$(GO) test -race -coverprofile=$(COVERAGE) ./...
	$(GO) tool cover -func=$(COVERAGE)

test-integration:
	@if [ -z "$$TEST_DB_URL" ]; then \
		echo "ERROR: TEST_DB_URL is not set. Export a postgres connection string."; \
		exit 1; \
	fi
	$(GO) test -tags integration -race -count=1 ./...

## ── Lint ─────────────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

## ── Migrations ───────────────────────────────────────────────────────────────

migrate-up:
	$(GO) run ./cmd/migrate up

migrate-down:
	$(GO) run ./cmd/migrate down 1

migrate-down-all:
	$(GO) run ./cmd/migrate down -all

## ── Docker ───────────────────────────────────────────────────────────────────

docker-build:
	docker build -t $(IMAGE):latest .

docker-up: env
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api

docker-clean:
	docker compose down -v

## ── Env setup ────────────────────────────────────────────────────────────────

env:
	@if [ ! -f .env ]; then \
		echo "→ .env not found, copying from .env.example"; \
		cp .env.example .env; \
	fi

## ── Clean ────────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/ $(COVERAGE) coverage.html

## ── Help ─────────────────────────────────────────────────────────────────────

help:
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "  build            Build the API binary → bin/$(BINARY)"
	@echo "  build-migrate    Build the migration runner → bin/migrate"
	@echo "  run              Build and run the API"
	@echo "  test             Run unit tests with race detector + coverage"
	@echo "  test-integration Run integration tests (requires TEST_DB_URL)"
	@echo "  lint             Run golangci-lint"
	@echo "  lint-fix         Run golangci-lint with auto-fix"
	@echo "  migrate-up       Run all pending migrations"
	@echo "  migrate-down     Roll back the last migration"
	@echo "  migrate-down-all Roll back all migrations"
	@echo "  docker-build     Build the Docker image"
	@echo "  docker-up        Start postgres + api via docker-compose"
	@echo "  docker-down      Stop docker-compose services"
	@echo "  docker-logs      Tail api logs"
	@echo "  docker-clean     Stop services and remove volumes"
	@echo "  clean            Remove build artifacts"
	@echo ""
