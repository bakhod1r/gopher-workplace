# Keep the Cache Refresh Alive After the Request Dies

## Intuition

A request context bundles three unrelated things: values, a deadline, and a cancellation signal. Most follow-up work wants some of that bundle and not the rest. Cache warming is the textbook case — it must keep the values (which tenant's cache am I writing?) and must lose the cancellation (the browser leaving is not a reason to abandon a half-written entry), and it needs a *new* deadline because the old one left with the cancellation.

`context.WithoutCancel` is the surgical tool for exactly this cut, and it was added to the standard library in Go 1.21 precisely because everyone had been reaching for `context.Background()` and silently dropping their trace ids.

## Approach

1. Guard on `ctx.Err()`.
2. `body, err := serve(ctx)`; bail out on error before doing anything else.
3. `detached := context.WithoutCancel(ctx)`.
4. `warmCtx, cancel := context.WithTimeout(detached, budget)`; `defer cancel()`.
5. Call `warm(warmCtx)`, ignore the result, return `body, nil`.

## Solution

```go
import (
	"context"
	"time"
)

// contextKey is the unexported type this package uses for its context values,
// so no other package can collide with it.
type contextKey string

// TenantKey addresses the tenant slug carried on every request context.
const TenantKey contextKey = "tenant"

// Serve renders the response for the current request.
type Serve func(ctx context.Context) (string, error)

// Warm repopulates the read-through cache for the tenant on the context.
type Warm func(ctx context.Context) error

// ServeAndWarm renders a page and then refreshes the cache entry behind it. The
// refresh must survive the request that triggered it: the browser has its
// answer and may disconnect at any moment, but abandoning a half-written cache
// entry would leave the next reader with a stale row. The refresh therefore
// runs on a context detached from the request's cancellation yet still carrying
// its values, under a budget of its own so it cannot run forever.
//
// The refresh is best-effort: its error never reaches the caller. A request
// whose rendering failed skips the refresh entirely.
//
// Examples:
//
//	ServeAndWarm(ctx, renders "page", warm, time.Second)          => "page", nil
//	ServeAndWarm(ctx, renderer that fails, warm, time.Second)     => "", the render error (no refresh)
//	ServeAndWarm(cancelled ctx, renderer, warm, time.Second)      => "", context.Canceled
func ServeAndWarm(ctx context.Context, serve Serve, warm Warm, budget time.Duration) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	body, err := serve(ctx)
	if err != nil {
		return "", err
	}

	warmCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer cancel()

	_ = warm(warmCtx)

	return body, nil
}
```

## Walkthrough

- **Normal request.** `warm` observes `Err() == nil`, a deadline an hour out, and the tenant `"acme"` — all three assertions in one call.
- **Client hangs up during rendering.** The renderer cancels the request itself and still returns the page. Because the refresh context was cut from `WithoutCancel`, `warm` sees `Err() == nil` and finishes the write. Had it used `ctx`, the entry would be truncated at exactly the worst moment.
- **Zero budget.** `WithTimeout(detached, 0)` is born expired, so `warm` sees `context.DeadlineExceeded` and can abandon early. The handler still returns `"page", nil` — the reader is not punished for a slow cache.
- **Renderer failed.** No body means nothing worth caching; skipping the refresh also stops a failing dependency from being hammered twice per request.
- **Already-dead request.** Nothing runs. There is no page to serve, so there is nothing to warm.

## Pitfalls

- Using `context.Background()` to detach: it works for cancellation but throws away the tenant, the trace, and every other value — the exact bug the test's tenant assertion catches.
- Detaching and forgetting the new `WithTimeout`: the refresh is now unbounded, and a stuck cache node pins a goroutine forever.
- `defer cancel()` where the value is never used is still required — dropping `cancel` leaks the timer until the budget elapses, which `go vet`'s lostcancel check will flag.
- Returning `warm`'s error to the caller: a cache miss on the *next* request is cheaper than a 500 on this one.
- Warming before serving: the user waits on work they do not need.
