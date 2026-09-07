# Worker Hand-Off Queue

## Intuition

`Wait` is not a promise that the thing you were waiting for has happened. It is a promise that you released the lock, were woken, and hold the lock again. Between the wake-up and reacquisition, any other goroutine can run — including the one that takes the only item. That is why a condition variable is always used with a loop.

## Approach

1. Read the wait as it is: check once, wait once, proceed.
2. Note that `Broadcast` wakes every parked worker for a single item.
3. Turn the `if` into a `for` so the predicate is rechecked after every wake-up.

## Solution

```go
	q.waiting++
	// CHANGE CODE BELOW THIS LINE
	for len(q.items) == 0 && !q.closed {
		q.cond.Wait()
	}
	// CHANGE CODE ABOVE THIS LINE
	q.waiting--
```

## Walkthrough

Two workers are parked with an empty queue. `Push` appends one item and broadcasts. Both workers wake and queue up for the mutex; the first takes the item and leaves. The second acquires the lock, and in the buggy version proceeds straight past the `if` it already evaluated — the queue is empty, so it returns `("", false)` and the worker treats that as "the queue is closed" and exits. With the `for`, that worker re-evaluates the predicate, finds the queue empty and not closed, and goes back to waiting; the next push feeds it. The same loop covers `Close`, which sets the second half of the predicate and broadcasts.

## Pitfalls

- Switching to `Signal` to wake exactly one waiter: it fixes this scenario and breaks `Close`, where every waiter must wake.
- Rechecking outside the lock — reading `len(q.items)` without the mutex is a data race, and the answer is stale by the time you act on it.
- Treating an empty queue as closed, which is what turns a missed wake-up into a silently shrinking worker pool.
- Waiting on a `sync.Cond` without holding its lock: `Wait` requires the lock to be held, and unlocks it for you.
