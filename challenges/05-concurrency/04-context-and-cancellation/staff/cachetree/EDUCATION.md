# Cache Tree

## Intuition

A `context.Context` bundles two unrelated things: a bag of values, and a lifetime. Inside a single request that bundling is a convenience. The moment you store a context in something that outlives the request, it becomes a trap — you wanted the values, and you also took the death sentence.

The planted bug stores the request context verbatim. Every later refresh derives from a context that was cancelled the moment the HTTP handler returned, so `load` receives a dead context and the refresh fails forever. Worse, until the entry is evicted, the cache pins the request's entire context chain — values, parents, and cancellation registrations — so a cache with a million entries retains a million request trees.

`context.WithoutCancel` exists for exactly this split: same values, no deadline, no cancellation.

## Approach

1. At `Put`, strip the cancellation before storing: `context.WithoutCancel(ctx)`.
2. Keep deriving the per-refresh context from the stored one with `WithCancel`, so a refresh can still be abandoned on its own terms.
3. Do not substitute `context.Background()`: it fixes the lifetime and throws away the tenant tag the loader needs.

## Solution

```go
func (c *Cache) Put(ctx context.Context, key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = entry{ctx: context.WithoutCancel(ctx), value: value}
}
```

## Walkthrough

- `TestPutAndGet` passes with the bug: storing and reading a value never touches the context.
- `TestRefreshOutlivesTheRequest` is the discriminator. It cancels the request first — as every finished request does — and then refreshes. The buggy version returns `context.Canceled`; the message names the cause.
- The same test asserts `Tenant(seen) == "acme"`, which is what rules out the tempting `context.Background()` "fix".
- The pressure test caches 100_000 entries from 100_000 finished requests, settles the goroutine count with a bounded yield loop, and then refreshes a sample from the front, middle and end of the cache.

## Pitfalls

- Storing `ctx` "so we can propagate the deadline later": the deadline you propagate belongs to a request that is over.
- Replacing it with `context.Background()`, which loses tenant, trace and locale — usually discovered in production by a cross-tenant read.
- Calling `WithoutCancel` at refresh time instead of at `Put` time: the entry still pins the request tree until eviction.
- Assuming an evicted entry releases the tree promptly — with an LRU holding minutes of traffic, "eventually" is a resident-memory problem.
