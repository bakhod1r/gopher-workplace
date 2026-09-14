# Middleware Chain

## Intuition

A middleware is a decorator for a function: same type in, same type out, one extra
behaviour. The only real design decision is which end of the list ends up outermost,
and the answer that reads correctly at the call site is "the first one listed" —
the order the request passes through.

Getting there means building the nest inside-out: start from the handler, wrap it in
the last middleware, then the one before it, until the first middleware is the
outermost layer.

## Approach

1. `Tag`, `Upper`: call `next`, then transform the response.
2. `Trace`: append before and after the `next` call.
3. `Reject`: check the request, answer directly or delegate.
4. `Chain`: return a middleware that folds the list right-to-left over the handler,
   skipping nils.

## Solution

```go
func Tag(name string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			return "<" + name + ">" + next(req) + "</" + name + ">"
		}
	}
}

func Upper() Middleware {
	return func(next Handler) Handler {
		return func(req string) string { return strings.ToUpper(next(req)) }
	}
}

func Trace(log *[]string, name string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			*log = append(*log, name)
			resp := next(req)
			*log = append(*log, name+":done")
			return resp
		}
	}
}

func Reject(block, msg string) Middleware {
	return func(next Handler) Handler {
		return func(req string) string {
			if req == block {
				return msg
			}
			return next(req)
		}
	}
}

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

## Walkthrough

`Chain(Tag("a"), Tag("b"))(Echo)`: the loop wraps `Echo` in `Tag("b")` first, then
wraps that in `Tag("a")`. Calling it, `Tag("a")` runs first and returns last, so the
response is `<a><b>x</b></a>` — the trace test makes the same nesting visible as
`one, two, two:done, one:done`.

`Reject` shows why middlewares take `next` rather than being a list of steps: it
simply does not call it, and everything inside — including the inner `Trace` — never
runs. The outer `Trace` still completes, because it is above the short circuit.

Deferring the whole fold until a handler is supplied is what makes a `Chain` value
reusable across routes.

## Pitfalls

- Iterating forwards, which makes the **last** middleware outermost — the tests
  spell this out because it is the usual mistake.
- Applying the fold eagerly at `Chain` time; there is no handler yet.
- Returning `nil` for `Chain()`, so an empty middleware list panics at the call site.
- Calling `next(req)` before deciding to short-circuit, doing the work you meant to skip.
- `Trace` capturing `log` by value instead of by pointer, losing every entry.
- Assuming a middleware runs entirely before the handler; the code after `next(req)`
  is the response half of the same function.
