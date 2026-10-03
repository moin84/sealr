VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build generate test lint

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/sealr ./cmd/sealr

## Regenerate the API client after backend/api/openapi.yaml changes.
generate:
	go generate ./...

test:
	go test -race ./...

lint:
	go vet ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
