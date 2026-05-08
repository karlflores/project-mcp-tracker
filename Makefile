BINARY     := mcp-tracker
IMAGE      := mcp-tracker
GO         := go
LDFLAGS    := -ldflags="-s -w"
COVERAGE   := coverage.out

.PHONY: all build build-migrate run test test-integration lint \
        migrate-up migrate-down \
        podman-build podman-up podman-down podman-logs \
        env clean help \
        web-install web-dev web-build web-test web-test-e2e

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

GO_PKGS := $(shell $(GO) list ./... | grep -v node_modules)

test:
	$(GO) test -race -coverprofile=$(COVERAGE) $(GO_PKGS)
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

## ── podman ───────────────────────────────────────────────────────────────────

podman-build:
	podman build -t $(IMAGE):latest .

podman-up: env
	podman compose up -d

podman-down:
	podman compose down

podman-logs:
	podman compose logs -f api

podman-clean:
	podman compose down -v

## ── Env setup ────────────────────────────────────────────────────────────────

env:
	@if [ ! -f .env ]; then \
		echo "→ .env not found, copying from .env.example"; \
		cp .env.example .env; \
	fi

## ── Frontend ─────────────────────────────────────────────────────────────────

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

web-test:
	cd web && npm test

web-test-e2e:
	cd web && npm run test:e2e

## ── Clean ────────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/ $(COVERAGE) coverage.html web/dist/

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
	@echo "  podman-build     Build the podman image"
	@echo "  podman-up        Start postgres + api via podman-compose"
	@echo "  podman-down      Stop podman-compose services"
	@echo "  podman-logs      Tail api logs"
	@echo "  podman-clean     Stop services and remove volumes"
	@echo "  clean            Remove build artifacts"
	@echo "  web-install      Install frontend npm dependencies"
	@echo "  web-dev          Start Vite dev server (hot reload)"
	@echo "  web-build        Build frontend to web/dist/"
	@echo "  web-test         Run Vitest unit tests"
	@echo "  web-test-e2e     Run Playwright e2e tests"
	@echo ""
