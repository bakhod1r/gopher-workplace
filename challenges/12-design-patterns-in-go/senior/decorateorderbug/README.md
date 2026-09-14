# Chain Built Inside Out

**Level:** senior  
**Topic:** 12-design-patterns-in-go — decorator

## Context

Routes are wired as

```go
h := Chain(Auth, RateLimit, Gzip)(handler)
```

with the documented meaning "first listed runs first". In production the rate
limiter is being consulted **before** auth, gzip wraps the auth error page, and a
rejected request still burns rate-limit budget. Single-middleware routes look fine,
which is most of the test suite.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[decorateorderbug.go](decorateorderbug.go). Find it and fix it.

`Chain(a, b, c)(h)` must behave as `a(b(c(h)))`: the first middleware sees the
request first and shapes the response last. Nil members stay skipped.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Chain(Tag("a"), Tag("b"))(Echo)("x")
Want:   "<a><b>x</b></a>"
Got:    "<b><a>x</a></b>"
```

**Example 2:**

```
Chain(Trace(&log, "one"), Trace(&log, "two"))(Echo)("x")

Want: ["one", "two", "two:done", "one:done"]
Got:  ["two", "one", "one:done", "two:done"]
```

**Example 3:**

```
Input:  Chain(Tag("a"))(Echo)("x")
Output: "<a>x</a>"      // one middleware: already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | Nesting is built from the inside out, so the list has to be consumed in the opposite direction to the one it reads in. |
| 2 | **Composition order** | `a(b(c(h)))` puts `a` outermost; a forward fold produces `c(b(a(h)))`. |
| 3 | **Accumulator loops** | `h = mw[i](h)` reassigns the accumulator, so the iteration direction *is* the semantics. |
| 4 | **Observable ordering** | Short-circuiting and before/after hooks make the order visible; a tag-only test may not. |
| 5 | **Test design** | One middleware, and any set of commutative middlewares, cannot distinguish the two directions. |

## Hint

The last middleware in the list must be the first one wrapped around the handler.

## Validate

```bash
make verify
```
