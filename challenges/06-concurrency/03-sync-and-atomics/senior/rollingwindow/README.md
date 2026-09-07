# Rolling Window

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The rate limiter keeps a rolling window of per-second request counts. Request goroutines add into the current bucket; the limiter sums the window on every request to decide whether to admit it. The buckets are plain `int64` fields accessed through `sync/atomic`, deliberately — a mutex on this path would serialise every request in the process.

The code in [rollingwindow.go](rollingwindow.go) compiles and reports the right totals in every single-threaded test. Under `-race` with live traffic it fails. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Sum` so that:

1. Every bucket read is safe against concurrent `Observe` and `Reset`.
2. The buckets stay plain `int64` accessed through `sync/atomic`; do not add a mutex.
3. The total is exact once the writers have finished.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
w.Observe(0, 3); w.Observe(1, 4); w.Sum()   => 7
```

**Example 2:**

```
w.Observe(0, 3); w.Reset(0); w.Sum()        => 0
```

**Example 3:**

```
NewWindow().Sum()   => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomicity is per access** | Every read *and* write of the word must use the atomic API — one plain read spoils it. |
| 2 | **Loops hide the plain read** | `total += w.buckets[i]` looks like arithmetic, not like a load. |
| 3 | **A sum is not a snapshot** | Even with atomic loads, the buckets are read at different instants; that is fine here and worth knowing. |
| 4 | **`-race` as the oracle** | The number usually looks plausible; the detector states the fault. |

## Hint

Three methods on this type read a bucket. Two of them agree on how.

## Validate

```bash
make verify
go test -race ./...
```
