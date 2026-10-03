package httpapi

import (
	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/apperr"
)

func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

// checkChangeValues enforces that "set" carries a value and "delete" doesn't.
func checkChangeValues(changes []api.Change) error {
	for _, c := range changes {
		switch {
		case c.Op == api.Set && c.Value == nil:
			return apperr.Invalid("key %q: a value is required to set it", c.Key)
		case c.Op == api.Delete && c.Value != nil:
			return apperr.Invalid("key %q: delete takes no value", c.Key)
		}
	}
	return nil
}
