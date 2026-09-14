# A Context Key Nobody Else Can Write

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The pricing cache guards against stampedes by marking the context while a fill is in flight, so a loader that reaches back into the cache is refused instead of recursing. After the tracing middleware shipped, cold keys started failing with `ErrAlreadyFilling` on the very first request — before any fill had started.

The code in [cachestampede.go](cachestampede.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FillInFlight` so that:

1. The in-flight marker is stored under a key no other package can produce.
2. `FillInFlight` reports `false` on a context that only carries other packages' values.
3. `WithFill` followed by `FillInFlight` round-trips the key.
4. `Fill` refuses a nested fill with `ErrAlreadyFilling` and otherwise returns the loader's result.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Fill(ctx, "prices:eu", loader)
Output: "eur-1.09", nil
```

**Example 2:**

```
Input:  FillInFlight(ctx carrying another package's "fill_key" value)
Output: "", false
```

_Explanation:_ a foreign value must never read as our marker.

**Example 3:**

```
Input:  Fill(ctx, "prices:eu", loader that calls Fill again)
Output: "outer", nil; the inner call returns ErrAlreadyFilling
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Context key collisions** | `Value` compares keys by interface equality — same dynamic type *and* value. |
| 2 | **Unexported key types** | `type k struct{}` is unforgeable outside the package, so no collision is possible. |
| 3 | **Values are a shared namespace** | Every middleware in the request path writes into the same context tree. |

## Hint

Two packages that both happen to write a string can be talking about entirely different things. What makes a key unique?

## Validate

```bash
make verify
go test -race ./...
```
