# Feature Matrix

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Every request asks the matrix which flags are on, and records an exposure for each flagged experience it renders. Reads dominate by orders of magnitude, which is why the state sits behind an `sync.RWMutex` rather than a plain mutex.

The code in [featurematrix.go](featurematrix.go) compiles, locks on every path, and corrupts the exposure counts as soon as two requests arrive together. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Record` so that:

1. Recording an exposure is safe against other recorders and readers.
2. `Enabled`, `Exposures` and `Flags` keep the shared read lock.
3. Counts are exact after concurrent traffic.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
m.Record("new-ui"); m.Exposures("new-ui")   => 1
```

**Example 2:**

```
NewMatrix([]string{"new-ui"}).Enabled("old-ui")   => false
```

**Example 3:**

```
24 goroutines × 200 records over 4 flags   => 1200 exposures each
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read lock, read only** | `RLock` admits many holders at once; two of them writing is a race by construction. |
| 2 | **`m[k]++` is a write** | It reads, adds and stores into the map — three writes' worth of hazard. |
| 3 | **Keep readers shared** | Only the writer needs upgrading; converting the readers throws away the concurrency. |
| 4 | **`-race` as the oracle** | Sequential tests cannot distinguish `RLock` from `Lock`. |

## Hint

One method in this file mutates state. Check which lock it takes.

## Validate

```bash
make verify
go test -race ./...
```
