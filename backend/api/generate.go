// Package api is the Sealr HTTP contract: openapi.yaml is the source of
// truth; api.gen.go holds the generated types, chi server interface, typed
// client (used by integration tests) and embedded spec (used for request
// validation). Regenerate with `go generate ./api`.
package api

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
