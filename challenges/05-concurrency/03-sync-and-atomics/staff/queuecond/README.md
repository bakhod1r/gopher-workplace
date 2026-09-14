# Worker Hand-Off Queue

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Ingest listeners push work; a pool of workers blocks in `Pop` until there is something to take. Several workers are parked at once, so `Push` uses `Broadcast` — waking a specific waiter is not possible when any of them may take the item.

Under load, workers exit early reporting an empty queue while the queue still has a backlog.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [queuecond.go](queuecond.go) so that:

1. `Pop` blocks until an item is available and returns it with `true`.
2. `Pop` returns `"", false` only once the queue is closed and drained.
3. A `Broadcast` that wakes more workers than there are items does not make the extra workers give up.
4. 100_000 items through a worker per core are neither lost nor duplicated.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  Push("a"); Pop()
Output: "a", true
```

**Example 2:**

```
Input:  Close(); Pop()
Output: "", false
```

**Example 3:**

```
Input:  two workers parked, Push one item
Output: one worker takes it; the other keeps waiting
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `Cond.Wait` guarantees nothing about the predicate | It guarantees only that you were woken and hold the lock again. What you waited *for* may already be gone. |
| 2 | Always `for`, never `if` | Between the wake-up and reacquiring the lock, another goroutine may have taken the item — the predicate must be rechecked. |
| 3 | `Broadcast` wakes everyone | With N waiters and one item, N-1 of them wake to a predicate that is false again. |
| 4 | Close is part of the predicate | The wait condition is "no items *and* not closed", so both exits are covered by the same loop. |

## Hint

Two workers are parked, one item is pushed, and `Broadcast` wakes both. Trace the second one line by line.

## Validate

```bash
make verify
```
