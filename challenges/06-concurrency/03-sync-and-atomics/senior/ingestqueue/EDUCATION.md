# Ingest Queue

## Intuition

`Cond.Wait` already contains the unlock. Its contract is precise: it must be called with `L` held, it releases `L` and suspends the goroutine as one atomic step, and it re-acquires `L` before it returns. That atomicity is the whole reason condition variables exist — it closes the window in which a producer could change the state and signal between your predicate check and your going to sleep.

Unlocking by hand before `Wait` re-opens that window *and* breaks the contract: `Wait` then calls `L.Unlock()` on a mutex nobody holds, which is a fatal runtime error.

## Approach

1. Take the lock once, at the top of `Pop`.
2. Loop on the predicate, calling `Wait` with the lock held and nothing else in the loop body.
3. Let the deferred `Unlock` release the lock on the way out.

## Solution

```go
func (q *Queue) Pop() string {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting.Add(1)
	for len(q.items) == 0 {
		q.cond.Wait()
	}
	q.waiting.Add(-1)
	item := q.items[0]
	q.items = q.items[1:]
	return item
}
```

## Walkthrough

- `TestPopAfterPush` pre-fills the queue, so the `for` body never runs and every case passes with the bug in place — the classic reason this ships.
- `TestPopBlocksUntilPush` forces the empty path: the consumer unlocks, calls `Wait`, and the runtime aborts with `sync: unlock of unlocked mutex`, failing the run.
- The `Waiting` gauge is incremented under the mutex, so the bounded spin cannot observe a "parked" consumer that has not actually reached `Wait` — no sleeps, no flaky wake-ups.
- `TestConcurrentProducersAndConsumers` parks 24 consumers before any push, then checks every payload is delivered exactly once.

## Pitfalls

- `mu.Unlock(); cond.Wait(); mu.Lock()` — the bug here. It looks symmetrical and is fatal.
- Calling `Wait` with no lock at all, which fails the same way.
- Using a second mutex for the condition than the one guarding the state: the predicate is then evaluated unprotected.
- Doing work between the predicate check and `Wait`, which re-opens the lost wake-up window even with correct locking.
