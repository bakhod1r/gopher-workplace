# Bounded Background Job Queue

## Intuition

A bounded queue is a mutex-protected slice plus two questions a goroutine may have to *wait* for an answer to: "is there room?" and "is there work?". A mutex alone cannot express waiting — spinning on `Lock`/check/`Unlock` burns a core. `sync.Cond` is exactly the missing piece: it parks a goroutine and hands the mutex back while it sleeps.

Give each question its own `Cond` over the *same* mutex. Then a `Pop` that frees a slot signals `notFull` and wakes a producer, never another consumer. Shutdown is the one event that falsifies both predicates for everyone at once — that is what `Broadcast` is for.

## Approach

1. `NewQueue`: clamp capacity to at least 1, allocate the struct, then `q.notFull = sync.NewCond(&q.mu)` and the same for `notEmpty`. The conds must be built *after* the struct exists so they point at its real mutex.
2. `Push`: lock; `for !closed && len(items) == capacity { notFull.Wait() }`; if closed, return `false`; append; `notEmpty.Signal()`; return `true`.
3. `Pop`: lock; `for len(items) == 0 && !closed { notEmpty.Wait() }`; if still empty, the queue is closed and drained — return `Job{}, false`; otherwise take `items[0]`, reslice, `notFull.Signal()`.
4. `Close`: lock; return early if already closed; set the flag; `Broadcast` on both.

## Solution

```go
func NewQueue(capacity int) *Queue {
	if capacity <= 0 {
		capacity = 1
	}
	q := &Queue{capacity: capacity}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Push(job Job) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for !q.closed && len(q.items) == q.capacity {
		q.notFull.Wait()
	}
	if q.closed {
		return false
	}
	q.items = append(q.items, job)
	q.notEmpty.Signal()
	return true
}

func (q *Queue) Pop() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	if len(q.items) == 0 {
		return Job{}, false
	}
	job := q.items[0]
	q.items = q.items[1:]
	q.notFull.Signal()
	return job, true
}

func (q *Queue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return
	}
	q.closed = true
	q.notFull.Broadcast()
	q.notEmpty.Broadcast()
}
```

## Walkthrough

Capacity 1, one producer pushing 0..49, one consumer popping:

- Producer pushes `0`. `len == capacity`, so the next `Push` enters the `for` and `Wait`s — the mutex is released while it sleeps, so the consumer can run.
- Consumer pops `0`, reslices to empty, `notFull.Signal()`. The producer wakes *inside* `Wait`, re-acquires the mutex, re-tests the loop condition, finds room, and appends `1`.
- Repeat 50 times. The invariant `Len() <= Cap()` holds at every observation because the length only ever changes under the mutex.

Shutdown in the producers/consumers test: four producers finish, the test calls `Close`, and three consumers are parked in `notEmpty.Wait()`. `Broadcast` wakes all three; each re-tests, finds `len(items) == 0`, and returns `false`, so the consumer loops exit and `cons.Wait()` returns.

## Pitfalls

- **`if` instead of `for`.** `Wait` returning means "you were woken", not "the predicate holds". With two consumers, one can drain the item the other was signalled about, and the loser then indexes `items[0]` on an empty slice.
- **`Signal` in `Close`.** Only one of the parked workers wakes; the rest sleep forever and the test hangs until the 30s timeout.
- **Building the cond on a copied mutex** — `sync.NewCond(&sync.Mutex{})` or building the cond before the struct — so `Wait` releases a *different* lock than callers hold. That deadlocks instantly.
- **Reading `q.items` or `q.closed` outside the mutex** for a "fast path". The race detector flags it, and it is a genuine data race on the slice header.
- **Waiting forever on a closed full queue.** The `Push` predicate must include `!q.closed`, otherwise `Close` broadcasts and the producer goes straight back to sleep.
- **Not draining on close.** Returning `false` from `Pop` as soon as `closed` is set silently drops queued jobs.
