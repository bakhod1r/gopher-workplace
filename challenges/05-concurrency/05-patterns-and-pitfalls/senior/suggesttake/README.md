# Suggestion Take Stage

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Autocomplete reads a suggestion feed, filters it through the ranker, and shows the first handful of matches. The feed is effectively unbounded — it is a live stream — so the take stage must be able to shut the upstream stages down the moment it has what it needs.

The code in [suggesttake.go](suggesttake.go) compiles and returns exactly the right suggestions, and it leaks two goroutines on every single call. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `TakeSuggestions` so that:

1. The first `sample` matching suggestions are returned, rendered, in feed order.
2. Once the take stage is finished, the filter and the generator stop — no goroutine outlives the call.
3. A `sample` below 1, an empty feed, or a feed with no matches all return an empty non-nil slice.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
TakeSuggestions(["go-a" "x" "go-b"], keep, 2, render) => ["s:go-a" "s:go-b"]
```

**Example 2:**

```
TakeSuggestions(["x"], keep, 2, render) => []
```

**Example 3:**

```
TakeSuggestions(nil, keep, 2, render) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation travels upstream** | Data flows generator → filter → take; the stop signal flows the other way. |
| 2 | **`close` as a broadcast** | Closing one channel wakes every stage selecting on it, with no bookkeeping. |
| 3 | **`defer` covers every exit** | The take stage has several ways out — full sample, exhausted feed, early return — and all of them must signal. |
| 4 | **Leaks are silent** | The output is correct, the test is green, and the process grows two goroutines per request. |

## Hint

Both upstream stages are already watching a channel. Who is supposed to close it?

## Validate

```bash
make verify
go test -race ./...
```
