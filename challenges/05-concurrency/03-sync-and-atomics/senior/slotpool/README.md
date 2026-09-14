# Slot Pool

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Workers borrow a connection slot before talking to the upstream database and give it back afterwards. The pool size is the hard limit the database will tolerate; handing out one slot more than exists means an unbounded connection storm.

The code in [slotpool.go](slotpool.go) compiles and behaves perfectly whenever a worker finds a slot immediately. Park three workers on an empty pool, release one slot, and all three walk through. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Acquire` so that:

1. A worker takes a slot only when one is actually free.
2. Waking up is not permission: the predicate is re-checked before proceeding.
3. `Free()` never goes negative and `Acquire` never returns a negative count.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewPool(2).Acquire()   => 1
```

**Example 2:**

```
3 workers park on an empty pool; one Release()   => exactly 1 is admitted
```

**Example 3:**

```
NewPool(1).Acquire(); p.Release(); p.Free()   => 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Cond.Wait` in a loop** | A wake-up means "re-check", never "proceed". |
| 2 | **Broadcast + scarce resource** | All waiters wake; the resource satisfies one of them. The loop is what sorts that out. |
| 3 | **Lost race, not lost wake-up** | The losers are not stuck — they park again and wait for the next release. |
| 4 | **Bounded waits in tests** | Overdraw is asserted inside a deadline window, so the failure is a message. |

## Hint

`Release` wakes everybody on purpose. How many of them may legally continue?

## Validate

```bash
make verify
go test -race ./...
```
