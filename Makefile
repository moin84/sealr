.PHONY: check test integration build build-api build-frontend build-cli test-frontend test-crypto-interop test-opaque-interop boundaries install-cli test-install-cli

check: boundaries
	@test -z "$$(gofmt -l sealr-backend sealr-cli tests)"
	cd sealr-backend && go vet ./... && go mod verify
	cd sealr-cli && go vet ./...
# CLI replaces sealr/backend with the local public protocol; `go mod verify` treats that replacement as a cached module and fails with a missing ziphash. Its external dependencies are also verified by the backend module.

test: check test-frontend test-crypto-interop test-opaque-interop test-install-cli
	cd sealr-backend && go test ./... && go test -race ./...
	cd sealr-cli && go test ./... && go test -race ./...

install-cli:
	sh sealr-cli/install.sh

test-install-cli:
	sh sealr-cli/install_test.sh

integration: build-cli
	./tests/e2e.sh
	./tests/postgres.sh
	./tests/dev.sh

build: build-api build-frontend build-cli

build-api:
	docker compose -f deployment/compose.dev.yaml build api

build-frontend:
	docker compose -f deployment/compose.dev.yaml build frontend

build-cli:
	docker build -f deployment/Dockerfile.cli -t sealr-cli:dev .

test-frontend:
	docker build -f deployment/Dockerfile.frontend --target test sealr-frontend

test-crypto-interop:
	./tests/browser-crypto-interop.sh

test-opaque-interop:
	./tests/opaque-browser-interop.sh

boundaries:
	@test -z "$$(find sealr-frontend -name '*.go')"
	@test -z "$$(rg 'sealr/backend/app|sealr/backend/internal' sealr-cli --glob '*.go')"
