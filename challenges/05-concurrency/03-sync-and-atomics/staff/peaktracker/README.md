# Peak Tracker

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The tracker records the highest concurrent-connection count the server has seen, and the capacity plan is built from that number. A peak that reads low is a fleet that is under-provisioned — and the samples only ever arrive from many goroutines at once, which is exactly the situation the tracker exists for.

The code in [peaktracker.go](peaktracker.go) compiles, uses an atomic, and reports the right answer for sequential samples. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Observe` so that:

1. Sequential samples report the highest value seen.
2. A brief spike observed by one goroutine survives the ordinary traffic around it.
3. `Max()` never decreases while samples are arriving.
4. 500 rounds of a spike against 32 concurrent observers all keep the spike.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Observe(3); Observe(1); Max()  => 3
```

**Example 2:**

```
no samples                      => 0
```

**Example 3:**

```
one goroutine observes 1_000_000 while others observe 0..199  => 1_000_000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomic ≠ atomic sequence** | `Load`, compare, `Store` is three steps with a gap between them. |
| 2 | **`CompareAndSwap`** | Commits only if the value is still the one the decision was made on. |
| 3 | **The retry loop** | A failed CAS means someone moved first; re-read and re-decide. |
| 4 | **Monotonic state** | "Only ever increases" is an invariant that a plain `Store` cannot uphold. |

## Hint

Two goroutines both read a max of 5. One is about to store 9, the other 6. Which store lands last?

## Validate

```bash
make verify
go test -race ./...
```
