# Wrapped Twice

## Intuition

`build` already returns the fully composed handler, and `Handler` stores it in
`r.wrapped`. Then it wraps that composed handler in the whole middleware list a
second time. Every layer therefore appears twice in the final call stack: once from
`build`, once from the extra loop.

Decorators are not idempotent. Doubling a formatting layer merely produces odd
output; doubling a counter, a rate limiter, a retry, or an audit log changes what
the system does.

## Approach

1. Build on a cache miss.
2. Return the cached handler directly.
3. Leave `Use` invalidating the cache — that part already works.

## Solution

```go
func (r *Router) Handler() Handler {
	if r.wrapped == nil {
		r.wrapped = r.build()
	}
	return r.wrapped
}
```

## Walkthrough

`NewRouter(Echo).Use(Tag("a")).Handler()` caches `Tag("a")(Echo)`, then re-wraps it
to `Tag("a")(Tag("a")(Echo))` and returns that — hence `<a><a>x</a></a>`. With two
middlewares the doubling is visible as a repeated pair: `<a><b><a><b>x</b></a></b></a>`.

The counter test is the one that matters operationally: one request, two increments.
Nothing in the output of a plain handler would have revealed that.

`TestUseAfterHandlerRebuilds` guards the other direction — the fix must not turn the
cache into a permanent snapshot, which is why `Use` sets `r.wrapped` back to nil.

## Pitfalls

- Deleting the cache instead of the extra wrapping: correct output, and the
  composition is rebuilt on every request.
- Caching in `Use` rather than `Handler`, so the handler is composed once per
  registration — quadratic wiring, and wrong for the last middleware added.
- Removing the nil reset in `Use`, which freezes the first composition and silently
  ignores later middlewares.
- Assuming a middleware is harmless when applied twice because the response looks right.
