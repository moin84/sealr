# syntax=docker/dockerfile:1
#
# Targets:
#   dev   Go toolchain; compose.dev.yaml mounts the source and runs it with `go run`.
#   prod  Static binary on distroless, non-root. The default target.

ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-alpine AS base
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# ---- dev -------------------------------------------------------------------
FROM base AS dev
ENV SEALR_ENV=development \
    GOCACHE=/go/cache/build
# Commands run as the host user (so files in bootstrap/ belong to them), so
# the Go caches must be writable by any UID. Dev image only.
RUN mkdir -p "$GOCACHE" && chmod -R a+rwX /go
ENTRYPOINT ["go", "run", "./cmd/sealr"]
CMD ["help"]

# ---- build -----------------------------------------------------------------
FROM base AS build
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/sealr ./cmd/sealr

# ---- prod (default) --------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS prod
ENV SEALR_ENV=production
COPY --from=build /out/sealr /usr/local/bin/sealr
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/sealr"]
CMD ["help"]
