.DEFAULT_GOAL := help

# ---- settings ----------------------------------------------------------------

# ENV selects the deployment environment: dev | prod
ENV      ?= dev
BIN      := bin/sealr
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
IMAGE    ?= sealr
LDFLAGS  := -s -w -X main.version=$(VERSION)

ENV_FILE := .env.$(ENV)
COMPOSE  := docker compose --env-file $(ENV_FILE) -f compose.yaml -f compose.$(ENV).yaml

TEST_PG_CONTAINER := sealr-test-postgres
TEST_PG_PORT      := 55432
TEST_DATABASE_URL := postgres://postgres:test@127.0.0.1:$(TEST_PG_PORT)/sealr?sslmode=disable

ifeq ($(filter $(ENV),dev prod),)
$(error ENV must be dev or prod, got "$(ENV)")
endif

.PHONY: help
help: ## Show targets
	@echo "Usage: make <target> [ENV=dev|prod]   (default ENV=dev)"
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

# ---- code ----------------------------------------------------------------------

.PHONY: fmt
fmt: ## Format code
	gofmt -w .

.PHONY: lint
lint: ## gofmt check and go vet
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run make fmt" && exit 1)
	go vet ./...
	go vet -tags integration ./...

.PHONY: test
test: ## Unit and architecture tests
	go test -count=1 ./...

.PHONY: test-integration
test-integration: ## Integration tests against a throwaway Postgres container
	@docker rm -f $(TEST_PG_CONTAINER) >/dev/null 2>&1 || true
	docker run -d --rm --name $(TEST_PG_CONTAINER) -e POSTGRES_PASSWORD=test -e POSTGRES_DB=sealr \
		-p 127.0.0.1:$(TEST_PG_PORT):5432 postgres:17-alpine >/dev/null
	@until docker exec $(TEST_PG_CONTAINER) psql -U postgres -d sealr -c 'select 1' >/dev/null 2>&1; do sleep 1; done
	SEALR_TEST_DATABASE_URL='$(TEST_DATABASE_URL)' go test -count=1 -tags integration ./... ; \
		status=$$?; docker rm -f $(TEST_PG_CONTAINER) >/dev/null; exit $$status

.PHONY: check
check: lint test ## Everything CI runs, except integration tests

.PHONY: build
build: ## Build the binary into bin/
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/sealr

.PHONY: docker
docker: ## Build the production image
	docker build --target prod --build-arg VERSION=$(VERSION) -t $(IMAGE):$(VERSION) .

# ---- environments (ENV=dev|prod) -------------------------------------------------

$(ENV_FILE):
	@echo "$(ENV_FILE) is missing: cp $(ENV_FILE).example $(ENV_FILE) and fill it in" && exit 1

.PHONY: up
up: $(ENV_FILE) ## Start Postgres for ENV
	$(COMPOSE) up -d --wait postgres

.PHONY: down
down: $(ENV_FILE) ## Stop ENV (data is kept)
	$(COMPOSE) --profile tools down

.PHONY: logs
logs: $(ENV_FILE) ## Follow Postgres logs for ENV
	$(COMPOSE) logs -f postgres

.PHONY: image
image: $(ENV_FILE) ## Build the sealr image for ENV
	$(COMPOSE) --profile tools build sealr

.PHONY: keygen
keygen: $(ENV_FILE) ## Generate bootstrap/master.key for ENV
	@mkdir -p bootstrap
	$(COMPOSE) run --rm --user "$$(id -u):$$(id -g)" sealr keygen --out /bootstrap/master.key

.PHONY: superadmin
superadmin: $(ENV_FILE) ## Create or update the super admin for ENV
	$(COMPOSE) run --rm --user "$$(id -u):$$(id -g)" sealr superadmin

.PHONY: migrate
migrate: $(ENV_FILE) ## Apply migrations for ENV
	$(COMPOSE) run --rm sealr migrate

.PHONY: psql
psql: $(ENV_FILE) ## Open psql in ENV's database
	$(COMPOSE) exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'
