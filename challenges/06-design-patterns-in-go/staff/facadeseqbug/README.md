# Eight Backends, One At A Time

**Level:** staff  
**Topic:** 12-design-patterns-in-go — facade

## Context

One dashboard render fans out to eight independent backends — orders, traffic,
errors, one per panel. Each answers in about 100 ms, so the page should take about
100 ms. It takes the best part of a second, and the trace shows why: eight spans,
laid end to end, none of them overlapping. Nothing in the page needs that ordering.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in [facadeseqbug.go](facadeseqbug.go).
Find it and fix it.

The backends are independent, so `Collect` must cost the slowest one, not the sum.
The graded test runs eight 100 ms backends and requires the whole call to finish
under 300 ms. Everything else must stay true:

- every backend is asked, even when an earlier one failed;
- the map holds a panel for each backend that answered, and none for one that did not;
- the returned error joins the failures **in fetcher order**, each wrapped as
  `facadeseqbug: <name>: <error>`, with the cause still reachable through `errors.Is`;
- the error is `nil` only when every backend succeeded.

The fix must not introduce a data race — `go test -race` has to stay clean.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
8 independent backends, each taking 100ms
Collect(ctx)

Want: ~100ms
Got:  808ms — one after another
```

**Example 2:**

```
orders ok, traffic fails, errors ok

Output: {"orders": …, "errors": …}, "facadeseqbug: traffic: backend unavailable"
        // already correct, and must stay correct
```

**Example 3:**

```
alpha fails, mid ok, beta fails

Output error: "facadeseqbug: alpha: a down\nfacadeseqbug: beta: b down"
        // fetcher order, not completion order
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | A facade over *independent* subsystems owns the fan-out; the caller cannot parallelise what it cannot see. |
| 2 | **Latency composition** | Serial work adds; concurrent work maxes. Eight 100 ms calls are either 800 ms or 100 ms, and the facade decides which. |
| 3 | **`sync.WaitGroup`** | `Add` before dispatch, `defer wg.Done()` in the worker, `Wait` before reading the results. |
| 4 | **Result slices vs maps** | Writing each result to its own index needs no lock; a shared map would need one. |
| 5 | **Deterministic joining** | Indexing by position keeps `errors.Join` output in fetcher order regardless of who finished first. |
| 6 | **Closures and dispatch** | A function literal that is *called* is not a function literal that is *started*. |

## Hint

Read the dispatch loop one token at a time. The `WaitGroup` is there, the closure
is there, the results are already written to per-index slots — so what is that
`wg.Wait()` actually waiting for?

## Validate

```bash
make verify
```
