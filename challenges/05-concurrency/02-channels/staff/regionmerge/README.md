# Regional Feed Merge

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The metrics pipeline merges two regional collector feeds into one stream. Each producer closes its feed when it has nothing left, and the merge closes its output when both are done.

Regions do not finish together. The primary is usually still streaming long after the standby has closed — and in a metrics pipeline, readings that quietly fail to arrive are the worst possible failure, because every dashboard downstream keeps showing a plausible number.

The code in [regionmerge.go](regionmerge.go) compiles, terminates, and closes its output exactly once. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `MergeRegions` so that:

1. Every reading a producer sent reaches `out` — no feed's tail is dropped when the other closes first.
2. Nothing is ever forwarded that a producer did not send (no zero-value `Reading`s).
3. `out` is closed exactly once, after **both** feeds are drained.
4. 100,000 readings merge with a **bounded goroutine count** (`runtime.NumGoroutine()` within a small constant of the baseline).
5. The merge allocates **nothing per message** (`testing.AllocsPerRun`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
primary sends 2, standby sends 3 => out receives exactly those 5 readings
```

**Example 2:**

```
standby closed immediately, primary sends 2000 => out receives all 2000
```

**Example 3:**

```
both feeds closed immediately => out is closed with nothing sent
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A closed channel is always ready** | `select` will keep choosing a drained feed's case forever, at roughly even odds against a live one. |
| 2 | **The two-value receive** | `v, ok := <-ch` is the only way to tell "a real value" from "the channel is closed"; `ok == false` always pairs with the zero value. |
| 3 | **Nil channels block forever** | Setting a drained channel to `nil` removes its case from the `select` — the idiom that makes a merge terminate correctly. |
| 4 | **Termination condition** | The loop ends when *every* input is nil, not when the first one closes. |
| 5 | **Who closes** | The merge owns `out` and closes it exactly once; closing early is how the tail gets lost. |

## Hint

The two feeds do not finish at the same time. Ask what should happen to a `select` case whose channel has closed while the *other* channel still has a thousand readings queued behind it — the case cannot simply be left in the `select`, and the loop cannot simply stop.

## Validate

```bash
make verify
go test -race ./...
```
