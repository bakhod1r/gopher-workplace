# The Breaker That Never Trips

**Level:** staff  
**Topic:** 06-design-patterns-in-go — fail fast

## Context

The breaker exists so that a dead upstream stops costing anything: after a few
consecutive failures it should refuse calls outright, for a cooldown, and then let
a single probe through.

During the last incident it never opened. Ten thousand requests, ten thousand
connections to a service that was already on the floor, each waiting out its
timeout before failing — and the upstream, which was recovering, stayed down
under the retry load. The dashboard showed the breaker `closed` and its failure
count sitting at zero, all the way through.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[failfastbreakerbug.go](failfastbreakerbug.go). Find it and fix it.

Required behaviour of `Call`:

- closed or half-open, `fn` runs and its outcome is recorded;
- consecutive failures accumulate, and `Failures()` reports the run;
- at `Threshold` consecutive failures the breaker **opens**, and while open `Call`
  returns `ErrOpen` **without calling `fn`**;
- a success clears the run and closes the breaker;
- under sustained failure the upstream sees `Threshold` calls plus one probe per
  cooldown window — the graded tests count 10 000 requests and four windows.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
threshold 5, upstream failing; 10_000 requests
Output: 5 upstream calls, State() == Open
```

**Example 2:**

```
fail, fail, succeed, fail   (threshold 3)
Output: still closed — the run restarted at the success
```

**Example 3:**

```
open, then advance past the cooldown, then 1000 requests
Output: exactly one probe reaches the upstream
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | The breaker's product is the call it *doesn't* make. Everything else is bookkeeping in service of that. |
| 2 | **Retry amplification** | A failing dependency plus uncapped retries is a load generator aimed at the thing that is already unhealthy. |
| 3 | **Consecutive vs cumulative** | The threshold is defined over a *run*; a success in the middle resets it. That is why the counter is state, not a metric. |
| 4 | **State written back** | Computing the new value and forgetting to store it leaves the state machine permanently in its initial state. |
| 5 | **Half-open probing** | One call per cooldown is how a breaker discovers recovery without re-flooding the upstream. |
| 6 | **Injectable clocks** | Time-based state machines are only testable if the clock is a dependency. |
| 7 | **Measure the upstream, not the breaker** | The honest assertion is "how many calls reached `fn`", not "what does `State()` say". |

## Hint

`Failures()` reads a field. Find every place that field is written.

## Validate

```bash
make verify
```
