// Package reqctx carries request-scoped metadata (client IP, user agent)
// from the transport layer to services, e.g. for audit records.
package reqctx

import "context"

type key int

const metaKey key = 0

type Meta struct {
	IP        string
	UserAgent string
}

func With(ctx context.Context, m Meta) context.Context { return context.WithValue(ctx, metaKey, m) }

func From(ctx context.Context) Meta {
	m, _ := ctx.Value(metaKey).(Meta)
	return m
}
