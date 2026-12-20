.PHONY: check test integration build build-api build-frontend build-cli test-frontend test-crypto-interop test-opaque-interop boundaries install-cli test-install-cli publish test-publish

check: boundaries
	@test -z "$$(gofmt -l sealr-backend sealr-cli tests)"
	cd sealr-backend && go vet ./... && go mod verify
	cd sealr-cli && go vet ./...
# CLI replaces sealr/backend with the local public protocol; `go mod verify` treats that replacement as a cached module and fails with a missing ziphash. Its external dependencies are also verified by the backend module.

test: check test-frontend test-crypto-interop test-opaque-interop test-publish test-install-cli
	cd sealr-backend && go test ./... && go test -race ./...
	cd sealr-cli && go test ./... && go test -race ./...

publish:
	sh deployment/publish.sh

test-publish:
	sh deployment/publish_test.sh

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
	@violations=$$(find sealr-cli -name '*.go' -exec grep -lE 'sealr/backend/(app|internal)' {} +); \
	if [ -n "$$violations" ]; then \
		echo "boundary violation: CLI imports backend implementation"; \
		echo "$$violations"; \
		exit 1; \
	fi
