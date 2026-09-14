# A Chain You Can Watch

## Intuition

A link in a chain of responsibility is a handler that owns another handler. Everything
it writes *before* delegating happens on the way in; everything after the delegate call
happens on the way out, as the stack unwinds. One `Wrap` therefore produces two log
entries at opposite ends of the request's life, and nesting `n` of them produces the
familiar `in in in out out out` shape for free.

Assembly runs the other way round from execution. To make `names[0]` the outermost
layer you have to wrap `names[len-1]` first: the last thing you wrap is the last thing
you build, and the last thing you build is what the caller ends up holding.

## Approach

1. `Wrap` returns a `HandlerFunc` closing over `name`, `log` and `next`.
2. Inside it: log `name+" in"`, call `next.Handle(req)`, log `name+" out"`, return the
   reply.
3. `Chain` starts with `h := base` and walks `names` backwards, reassigning
   `h = Wrap(names[i], log, h)`.
4. With no names the loop never runs, so `base` comes straight back out.

## Solution

```go
func Wrap(name string, log *Log, next Handler) Handler {
	return HandlerFunc(func(req string) string {
		log.Add(name + " in")
		reply := next.Handle(req)
		log.Add(name + " out")
		return reply
	})
}

func Chain(base Handler, log *Log, names ...string) Handler {
	h := base
	for i := len(names) - 1; i >= 0; i-- {
		h = Wrap(names[i], log, h)
	}
	return h
}
```

## Walkthrough

`Chain(base, &log, "a", "b", "c")` wraps `base` in `c`, wraps that in `b`, wraps that in
`a`, and returns the `a` link. Handling it calls `a`'s closure, which logs `a in` and
calls `b`, which logs `b in` and calls `c`, which logs `c in` and calls `base`. `base`
returns `"ok"`; each closure then logs its `out` entry as its own call returns, giving
`c out`, `b out`, `a out`.

`TestChainDoesNotHandleAtBuildTime` pins the other half of the contract: `Chain` only
allocates closures. If you called `next.Handle` while building — a common slip when the
loop body is written as `Wrap(...).Handle(req)` — the log would already be populated
before the first request arrives.

## Pitfalls

- Looping forwards over `names`, which makes the *last* name outermost and reverses the
  whole log.
- Logging `name+" out"` before `next.Handle`, or in a `defer` placed after the call —
  the entry order stops reflecting the nesting.
- Returning something other than `next`'s reply (an empty string, or `req`), so the
  wrapper quietly changes the answer.
- Passing `Log` by value: each link then appends to its own copy and the caller sees an
  empty log.
- Capturing the loop index and reading `names[i]` inside the closure — by handling time
  the loop is over.
- Special-casing one name instead of letting the loop handle `len(names) == 0`.
