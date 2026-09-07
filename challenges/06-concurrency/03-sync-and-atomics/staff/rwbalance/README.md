# RW Balance

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The ledger is read a thousand times for every write: every request checks a balance, only payments move one. That is why it is guarded by an `RWMutex` — readers run in parallel, writers take the ledger alone.

The accounts themselves are fixed at construction; only the amounts change. Money that evaporates here does not show up as an error, it shows up as a reconciliation gap at the end of the day.

The code in [rwbalance.go](rwbalance.go) compiles and is correct under sequential use. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Credit` so that:

1. Sequential credits still accumulate, and unknown accounts are ignored.
2. 32 goroutines × 2_000 credits on one account sum exactly.
3. Readers running concurrently with writers never observe a corrupted total.
4. `go test -race` is clean.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
l.Credit("a", 5); l.Credit("a", 3); l.Balance("a")  => 8
```

**Example 2:**

```
l.Credit("missing", 100); l.Total()                 => unchanged
```

**Example 3:**

```
64_000 concurrent credits of 1                      => Balance == 64000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What `RLock` promises** | Many holders at once — therefore it may only be used by code that reads. |
| 2 | **Mutation through a pointer** | Not touching the map does not make `*p += n` a read; it is a read-modify-write. |
| 3 | **Lost updates** | Two increments that interleave produce one increment, silently. |
| 4 | **`Lock` excludes readers too** | That exclusion is what makes a writer's update atomic with respect to `Total`. |

## Hint

`*p += amount` expands to load, add, store. How many goroutines are allowed inside that sequence at the same time under the lock this code takes?

## Validate

```bash
make verify
go test -race ./...
```
