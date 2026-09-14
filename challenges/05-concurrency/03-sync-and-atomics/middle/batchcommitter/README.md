# Group-Commit Batcher

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

Every write-ahead log faces the same problem: a thousand writers a second, and a flush that costs the same whether it carries one record or four hundred. Flushing per writer wastes the device; buffering on a timer adds latency to every write.

Group commit solves it without a timer. Whichever writer arrives while no flush is in progress becomes the **leader**: it scoops up everything pending, flushes the whole batch in one call, and wakes the **followers** whose records rode along in that batch. Under light load a writer is its own leader and flushes immediately; under heavy load batches grow naturally with the arrival rate. Nobody's `Add` returns before their record is actually out.

## Task

Implement the exported function(s) in [batchcommitter.go](batchcommitter.go) so that `Add`:

1. Appends the record under the mutex and remembers `myGen := c.gen`.
2. Loops while `c.lastDone < myGen` — that is the "my record has not been flushed yet" predicate.
3. If a flush is in progress, `Wait` and loop again.
4. Otherwise become the leader: take `c.pending` as the batch, remember `commitGen := c.gen`, reset `pending` to nil, advance `c.gen`, and set `committing`.
5. **Unlock**, call `c.flush(batch)`, and relock — the flush must not be done holding the mutex.
6. Bump the counters, set `c.lastDone = commitGen`, clear `committing`, and `Broadcast`.
7. Return `myGen`.

`NewCommitter` starts `gen` at 1 with `lastDone` at 0 and attaches the `Cond`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  c := NewCommitter(f); c.Add("r1")
Output: 1   // no flush in progress, so this writer led its own batch
```

**Example 2:**

```
Input:  c := NewCommitter(f); c.Add("r1"); c.Add("r2"); c.Batches()
Output: 2   // sequential writers never overlap, so never group
```

**Example 3:**

```
Input:  one writer inside flush, nine more Add concurrently, then release
Output: Batches() == 2 — the nine went out in one batch
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Leader/follower batching** | The role is decided by timing, not configuration — no dedicated flusher goroutine. |
| 2 | **Generation numbers** | A monotone counter turns "has my work been done?" into an integer comparison a waiter can re-test. |
| 3 | **Never flush under the lock** | Unlock before the slow call, relock after; the invariants are restored on the far side. |
| 4 | **`for` around Wait** | After `Broadcast` a follower must re-test `lastDone`, and may have to lead the *next* batch itself. |
| 5 | **Broadcast** | Every follower of a completed generation becomes runnable at once. |

## Hint

The tricky case: a writer that arrives while a flush is running lands in the *next* generation, because the leader already advanced `c.gen` and took the old `pending`. When it wakes, `lastDone` is the generation before its own — so the `for` loop runs again and it becomes the leader of its own batch. That single loop handles both roles.

## Validate

```bash
make verify
go test -race ./...
```
