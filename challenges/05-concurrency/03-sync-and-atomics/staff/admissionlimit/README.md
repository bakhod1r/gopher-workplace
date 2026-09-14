# Downstream Admission Limiter

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

The downstream team gave us a hard concurrency cap. The limiter sits on the request path, so it is lock-free and allocation-free: an `atomic.Int64` of in-flight requests, checked against the cap before each request is admitted.

The downstream service reports bursts above the agreed cap, always when our own traffic spikes.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [admissionlimit.go](admissionlimit.go) so that:

1. `Acquire` admits a request while fewer than `limit` are in flight, and reports `false` otherwise.
2. Two callers that read the count at the same moment cannot both be admitted past the cap.
3. Under 100_000 attempts across every core, peak observed concurrency never exceeds the limit.
4. `Acquire` and `Release` stay lock-free and allocation-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  limit 2; Acquire, Acquire
Output: true, true
```

**Example 2:**

```
Input:  then a third Acquire
Output: false
```

**Example 3:**

```
Input:  Release then Acquire
Output: true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Check-then-act is not atomic | Two atomic operations are two operations; the value can change between them and usually does under load. |
| 2 | Compare-and-swap | CAS makes "act only if the value is still what I read" a single indivisible step — the retry loop is the price. |
| 3 | Contention is when it matters | At low traffic the window is never hit; the cap fails precisely during the spike it exists to contain. |
| 4 | Atomicity is per-operation | Making the *field* atomic tells you nothing about whether a read-decide-write sequence is atomic. |

## Hint

Two goroutines both read `inFlight` as `limit - 1`. Follow both of them to the next line.

## Validate

```bash
make verify
```
