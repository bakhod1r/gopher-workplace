# Middleware Chain

**Level:** middle  
**Topic:** 06-design-patterns-in-go — decorator

## Context

Every handler needs the same four wrappers, always in the same order. Writing
`auth(log(limit(gzip(h))))` at each route is unreadable and gets the order wrong
sooner or later. `Chain` builds that nesting once, from a list read the way the
request travels: first listed is outermost.

## Task

Implement the stub(s) in [decoratechain.go](decoratechain.go):

1. Implement the middlewares `Tag`, `Upper`, `Trace`, `Reject`.
2. Implement `Chain`: the first middleware is outermost, so `Chain(a, b, c)(h)`
   behaves as `a(b(c(h)))`.
3. Skip nil middlewares, return a working pass-through for `Chain()`, and never
   return nil.

A short-circuiting middleware (`Reject`) must be able to answer without calling
`next`, and the chain must be reusable across handlers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Chain(Tag("a"), Tag("b"))(Echo)("x")
Output: "<a><b>x</b></a>"
```

**Example 2:**

```
Chain(Trace(&log, "one"), Trace(&log, "two"))(Echo)("x")
log: ["one", "two", "two:done", "one:done"]
```

**Example 3:**

```
Chain(Trace(&log, "outer"), Reject("stop", "denied"), Trace(&log, "inner"))(Echo)("stop")
Output: "denied"; log: ["outer", "outer:done"]      // inner never runs
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | A middleware takes a handler and returns a handler, so decorations nest without the handler knowing. |
| 2 | **Composition order** | Building the nest requires iterating the list backwards, or folding from the innermost outwards. |
| 3 | **Higher-order functions** | `Chain` returns a `Middleware`, which is itself composable — chains nest inside chains. |
| 4 | **Short-circuiting** | Calling `next` is a decision, not an obligation; a middleware that answers itself must stop the rest. |
| 5 | **Identity element** | `Chain()` must return the middleware that changes nothing, not nil. |
| 6 | **Before and after** | Work before `next(req)` sees the request; work after it sees the response — one function covers both phases. |

## Hint

To put the first middleware outermost, wrap starting from the last one.

## Validate

```bash
make verify
```
