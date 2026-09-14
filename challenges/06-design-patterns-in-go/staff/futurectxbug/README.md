# Waiters That Never Leave

**Level:** staff  
**Topic:** 06-design-patterns-in-go — futures and promises

## Context

`Get` takes a `context.Context`. Every caller passes their request's context, as
they should, and everyone assumes that means the wait is bounded.

Then an upstream starts dropping connections. Those futures are never resolved —
nobody is left to resolve them — and the service's goroutine count begins a
straight-line climb: a few thousand per hour, each one holding a request, a
buffer, a connection. Timeouts fire at the HTTP layer and the client gets its
error, but the goroutine underneath is still parked, and it will be parked
tomorrow.

The parameter is there. The function ignores it.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[futurectxbug.go](futurectxbug.go). Find it and fix it.

Required behaviour of `Get`:

- a resolved future returns its value and error immediately;
- an unresolved one waits — and returns `"", ctx.Err()` as soon as the context is
  cancelled or its deadline passes;
- giving up releases the waiter: 200 abandoned waits leave no goroutines behind
  (the graded test measures `runtime.NumGoroutine`);
- one waiter giving up must not disturb the others, and a live context must not
  stop a resolution from being returned;
- `Get` stays repeatable and safe from many goroutines.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
f.Resolve("ok", nil); f.Get(ctx)
Output: "ok", nil
```

**Example 2:**

```
unresolved.Get(ctxWith20msDeadline)
Output: "", context.DeadlineExceeded — after about 20ms
```

**Example 3:**

```
200 goroutines call Get on a future nobody resolves, each with a 10ms deadline
Output: all 200 return, and the goroutine count comes back down
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Futures and cancellation** | A future models work you do not control. "Wait until it finishes" is only safe if finishing is guaranteed — and it never is. |
| 2 | **`select` over done + ctx.Done()** | The canonical bounded wait. One extra case turns an unbounded park into a cancellable one. |
| 3 | **Goroutine leaks** | A parked goroutine is live memory: its stack plus everything it captured. Leaks show as a rising goroutine count, not as a heap alarm. |
| 4 | **Cancellation is cooperative** | A context cannot stop anything by itself; it only signals. Code that never looks at `Done()` cannot be cancelled. |
| 5 | **A deadline at the edge is not enough** | The HTTP layer timing out returns a response; it does not unblock the goroutine still waiting underneath. |
| 6 | **`ctx.Err()` as the outcome** | `Canceled` and `DeadlineExceeded` are what callers match on; return them unwrapped. |
| 7 | **Measuring leaks in tests** | `runtime.NumGoroutine` before and after, with slack and a retry loop, turns a leak into an assertion. |

## Hint

Count the channels `Get` could wait on. It waits on one.

## Validate

```bash
make verify
```
