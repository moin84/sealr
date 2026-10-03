VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build generate test lint image dev-db

## Build the server binary (embeds whatever is in internal/web/dist).
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/sealr-server ./cmd/sealr-server

## Regenerate API code and sqlc queries after editing api/openapi.yaml or SQL.
generate:
	go generate ./api
	sqlc generate

## Unit + integration tests (integration tests start Postgres via Docker).
test:
	go test -race ./...

lint:
	go vet ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

## Production image with the web app embedded.
image:
	docker build -f Dockerfile -t sealr-server:$(VERSION) --build-arg VERSION=$(VERSION) ..

## Local Postgres on :5432.
dev-db:
	docker run -d --name sealr-dev-db -e POSTGRES_USER=sealr -e POSTGRES_PASSWORD=sealr -e POSTGRES_DB=sealr -p 5432:5432 postgres:17-alpine
