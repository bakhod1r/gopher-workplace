# A Context Key Nobody Else Can Write

## Intuition

`ctx.Value` is one flat namespace shared by every package on the request path, and lookup is plain interface equality. A plain `string` key can be written by anyone who types the same characters — so a tracing middleware storing a request id under `"fill_key"` becomes, to this package, a fill in flight. An unexported key *type* cannot be named, let alone constructed, from outside.

## Approach

1. Declare an unexported key type: `type fillKeyType struct{}`.
2. Use a single value of it as the key: `var fillKey = fillKeyType{}`.
3. `WithFill` and `FillInFlight` keep working unchanged — only the key's identity changed.
4. The comma-ok assertion to `string` now only matches values this package stored.

## Solution

```go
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

type fillKeyType struct{}

var fillKey = fillKeyType{}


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
```

## Walkthrough

- `foreign_value_is_not_a_marker` builds a context carrying `"req-7f3a"` under the plain string `"fill_key"`.
- With the defect the keys are equal, so `ctx.Value(fillKey)` returns `"req-7f3a"`, the assertion to `string` succeeds, and `FillInFlight` reports a fill that never started.
- `Fill` then refuses every cold key with `ErrAlreadyFilling`.
- With `fillKeyType{}` the lookup misses the middleware's entry entirely, and `own_marker_is_found` shows our own value still round-trips.

## Pitfalls

- The defect: `const fillKey = "fill_key"` is an ordinary string key any package can collide with. Fix: an unexported struct key type.
- `type fillKey string` is better but still forgeable inside the package and noisy; an empty struct type costs nothing.
- Exporting the key, which invites exactly the collisions the type was meant to prevent.
- Skipping the comma-ok assertion — a colliding value of another type then panics instead of missing.
