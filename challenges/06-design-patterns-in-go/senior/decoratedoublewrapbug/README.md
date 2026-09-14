# Wrapped Twice

**Level:** senior  
**Topic:** 06-design-patterns-in-go — decorator

## Context

The router caches its composed handler so wiring is paid once. Metrics say every
request increments the request counter twice, latency middleware reports each
request nested inside itself, and the audit log has duplicate entries. The
middleware list is correct, and `build` composes it correctly.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[decoratedoublewrapbug.go](decoratedoublewrapbug.go). Find it and fix it.

`Handler()` must return a handler with each registered middleware applied **exactly
once**, no matter how many times it is called, while still picking up middlewares
added later by `Use`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewRouter(Echo).Use(Tag("a")).Handler()("x")
Want:   "<a>x</a>"
Got:    "<a><a>x</a></a>"
```

**Example 2:**

```
c := &Counter{}
h := NewRouter(Echo).Use(Count(c)).Handler()
h("x")

Want: c.N == 1
Got:  c.N == 2
```

**Example 3:**

```
Input:  NewRouter(Echo).Handler()("x")
Output: "x"      // no middleware: already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Decorator pattern** | Wrapping is not idempotent: applying the same layer twice runs its side effects twice. |
| 2 | **Caching composition** | The cache must be *returned*, not used as a starting point for wrapping again. |
| 3 | **Invalidation** | `Use` clearing the cache is the other half of the contract; both halves have to agree. |
| 4 | **Side effects vs pure layers** | A tag layer merely looks odd doubled; a counter, a rate limiter, or an audit log is wrong. |
| 5 | **Reading a cache idiom** | `if x == nil { x = build() }` is normally followed by `return x` — anything else deserves suspicion. |

## Hint

The cached handler is already fully wrapped when it is stored.

## Validate

```bash
make verify
```
