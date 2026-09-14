# Chain Built Inside Out

## Intuition

`h = mw[i](h)` wraps the current handler in one more layer. Whichever middleware is
applied **last** ends up outermost. Iterating forwards therefore makes the last
element of the list the outer layer — precisely backwards from the documented
"first listed runs first".

The failure is invisible with one middleware, and invisible with middlewares that
commute. It shows up as soon as something short-circuits, or as soon as one layer
transforms what another layer produced.

## Approach

1. Walk the list backwards.
2. Wrap the innermost (last listed) middleware around the handler first.
3. Keep the nil-skip and the deferred application, both already correct.

## Solution

```go
func Chain(mw ...Middleware) Middleware {
	return func(h Handler) Handler {
		for i := len(mw) - 1; i >= 0; i-- {
			if mw[i] == nil {
				continue
			}
			h = mw[i](h)
		}
		return h
	}
}
```

`slices.Backward(mw)` expresses the same loop if you prefer a range.

## Walkthrough

With `Chain(Tag("a"), Tag("b"))`, the buggy loop wraps `Echo` in `Tag("a")`, then
wraps *that* in `Tag("b")`, producing `<b><a>x</a></b>`. Reversed, `Tag("b")` goes on
first and `Tag("a")` ends up outside: `<a><b>x</b></a>`.

The trace test makes the practical consequence explicit: `["two", "one", …]` means
the second middleware in the list runs first — which for `Chain(Auth, RateLimit, …)`
means the rate limiter runs before authentication, exactly the production symptom.

## Pitfalls

- Reversing the slice in place with `slices.Reverse(mw)`: it mutates the caller's
  variadic slice, and the second use of the same `Chain` value reverses it again.
- Building a reversed copy per call — correct but allocates on every wire-up.
- Reversing the *handler* application instead, which changes nothing.
- Concluding it works because `Chain(Tag("a"))` passes.
- Documenting the observed order instead of fixing it, leaving every call site to
  remember which chain reads which way.
