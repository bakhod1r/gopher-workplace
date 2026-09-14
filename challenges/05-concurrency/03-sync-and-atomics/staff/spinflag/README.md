# Startup Readiness Barrier

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Serving goroutines start before the process is ready and spin on a readiness flag; one goroutine marks readiness once the caches are warm. Spinning was chosen deliberately — the wait is microseconds and a per-worker channel receive measured slower.

`-race` reports the flag on every startup, and on some builds workers have been seen spinning long after readiness was marked.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [spinflag.go](spinflag.go) so that:

1. `IsReady` reports false until `Mark`, true afterwards.
2. A goroutine spinning in `Await` observes a `Mark` made by another goroutine.
3. The flag accesses are synchronised — clean under `-race`.
4. `IsReady` allocates nothing; 100_000 barriers complete.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  fresh Readiness
Output: IsReady() = false
```

**Example 2:**

```
Input:  Mark()
Output: IsReady() = true
```

**Example 3:**

```
Input:  Await() in a goroutine, then Mark()
Output: Await returns
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | A racy loop may never terminate | The compiler can hoist a plain read out of a loop, turning `for !r.ready` into "read once, spin for ever". |
| 2 | `runtime.Gosched` is not a barrier | Yielding lets other goroutines run; it does not force the spinning goroutine to re-read memory. |
| 3 | `atomic.Bool` is the cheapest fix | A relaxed-looking load with the ordering guarantees the memory model requires — and no allocation. |
| 4 | Spin waits need atomics most | The busier the loop, the more the optimiser is entitled to do to it. |

## Hint

Ask what the compiler is allowed to assume about `r.ready` inside a loop that never writes it.

## Validate

```bash
make verify
```
