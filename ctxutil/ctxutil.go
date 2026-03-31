// Package ctxutil provides context value helpers with type safety.
package ctxutil

import (
	"context"
	"fmt"
)

// MustGet retrieves a typed value from context or panics.
func MustGet[T any](ctx context.Context, key any) T {
	val, ok := ctx.Value(key).(T)
	if !ok {
		panic(fmt.Sprintf("ctxutil: key %v not found or wrong type", key))
	}
	return val
}

// Get retrieves a typed value from context.
func Get[T any](ctx context.Context, key any) (T, bool) {
	val, ok := ctx.Value(key).(T)
	return val, ok
}
