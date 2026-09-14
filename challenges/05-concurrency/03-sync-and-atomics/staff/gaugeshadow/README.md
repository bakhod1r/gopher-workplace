# Lock-Free Runtime Gauge

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Queue depth, in-flight requests, bytes buffered — the gauges the admission controller consults on every request and the scrape endpoint reads from its own goroutine. Writes use the atomic package; the type is documented as safe for concurrent use and allocation-free.

The race detector disagrees, and long-running processes report gauge values that lag reality indefinitely.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [gaugeshadow.go](gaugeshadow.go) so that:

1. `Get` reports the value the last `Set` or `Add` established.
2. Reads and writes from different goroutines are properly paired — clean under `-race`.
3. 100_000 concurrent updates lose nothing.
4. `Add` plus `Get` allocate zero times per operation.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  zero value
Output: Get() = 0
```

**Example 2:**

```
Input:  Set(7)
Output: Get() = 7
```

**Example 3:**

```
Input:  Set(7); Add(3)
Output: Get() = 10
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Atomics come in pairs | A store is only atomic with respect to *loads that are also atomic*; one plain read voids the guarantee for that access. |
| 2 | What a plain load may do | The compiler may hoist it out of a loop or keep the value in a register indefinitely, so a reader can miss every later write. |
| 3 | `-race` sees it directly | Mixing atomic and non-atomic access to the same word is reported as a data race, which is why this fails before any value assertion does. |
| 4 | Cost of correctness | `atomic.LoadInt64` on modern hardware is an ordinary load plus a compiler barrier — no allocation, no lock, no reason to skip it. |

## Hint

`Set` and `Add` both go through `sync/atomic`. Read `Get` again and ask what it is paired with.

## Validate

```bash
make verify
```
