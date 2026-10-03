# syntax=docker/dockerfile:1
# Build from the repository root (the web app is embedded into the server):
#   docker build -f backend/Dockerfile .

# Build stages run on the native platform; Go cross-compiles for the target,
# so multi-arch builds need no emulation.

# 1. Build the web frontend into backend/internal/web/dist.
FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY backend/api /src/backend/api
COPY frontend ./
RUN mkdir -p /src/backend/internal/web/dist && npm run build

# 2. Build the server with the frontend embedded.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG VERSION=dev
ARG TARGETOS TARGETARCH
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
COPY --from=web /src/backend/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/sealr-server ./cmd/sealr-server

# 3. Minimal runtime: the static binary plus CA certificates (for a remote
#    database with sslmode=verify-full), non-root. No shell, tzdata or passwd.
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/sealr-server /sealr-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/sealr-server"]
CMD ["serve"]
