CACHE_DIR := $(CURDIR)/.cache/go-build
GO := env -u GOROOT GOCACHE=$(CACHE_DIR) go

.PHONY: dev build test clean docker backend frontend

dev:
	@mkdir -p $(CACHE_DIR)
	@echo "Starting backend on :8080"
	@$(GO) run ./cmd/server/ &
	@echo "Starting frontend on :5173"
	@cd web && npm run dev

backend:
	@mkdir -p $(CACHE_DIR)
	@$(GO) run ./cmd/server/

frontend:
	@cd web && npm run dev

build:
	@mkdir -p $(CACHE_DIR)
	@$(GO) build -o bin/goforge ./cmd/server/
	@cd web && npm run build

test:
	@mkdir -p $(CACHE_DIR)
	@$(GO) test ./... -v -cover
	@cd web && npx tsc --noEmit

docker:
	docker compose up --build

clean:
	rm -rf bin .cache web/dist
