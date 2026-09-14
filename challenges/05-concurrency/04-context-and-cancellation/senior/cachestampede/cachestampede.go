// Package cachestampede — Gopher Workplace challenge.
package cachestampede

import (
	"context"
	"errors"
	"fmt"
)

// Load recomputes the cached value for a key.
type Load func(ctx context.Context, key string) (string, error)

// ErrAlreadyFilling reports a nested fill: the goroutine asking for a value is
// already inside a fill, and letting it recurse is how one cold key turns into
// a stampede against the origin.
var ErrAlreadyFilling = errors.New("cache fill already in flight")

// CHANGE CODE BELOW THIS LINE
const fillKey = "fill_key"

// CHANGE CODE ABOVE THIS LINE

// WithFill marks ctx as being inside a fill for key.
func WithFill(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, fillKey, key)
}

// FillInFlight reports the key this context is already filling, if any.
func FillInFlight(ctx context.Context) (string, bool) {
	key, ok := ctx.Value(fillKey).(string)
	return key, ok
}

// Fill recomputes key, refusing to start a fill from inside another one. The
// marker travels on the context, which every middleware in the request path
// also writes to.
//
// Examples:
//
//	Fill(ctx, "prices:eu", loader)                 => the loaded value, nil
//	Fill(inside a fill, "prices:eu", loader)       => "", ErrAlreadyFilling
//	Fill(ctx carrying another package's value, ...) => the loaded value, nil
func Fill(ctx context.Context, key string, load Load) (string, error) {
	if inflight, ok := FillInFlight(ctx); ok {
		return "", fmt.Errorf("%w: %s", ErrAlreadyFilling, inflight)
	}
	return load(WithFill(ctx, key), key)
}
