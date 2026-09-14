# Bounded Background Job Queue

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

HTTP handlers enqueue background jobs; a worker pool drains them. The buffer between the two is bounded on purpose — when workers fall behind, producers must *block* rather than let an unbounded backlog eat the heap. Shutdown has to be clean too: closing the queue wakes everybody, rejects new work, and still lets consumers drain what is already queued.

That is two waiting conditions over one piece of shared state: "there is room" and "there is work". `sync.Cond` is the tool; the design decision is how many of them, and whether each wake-up is a `Signal` or a `Broadcast`.

## Task

Implement the exported function(s) in [jobqueue.go](jobqueue.go) so that:

1. `NewQueue` clamps a non-positive capacity to 1 and attaches **both** `notFull` and `notEmpty` to the queue's own mutex.
2. `Push` waits while the queue is full and open, returns `false` if closed, otherwise appends and signals `notEmpty`.
3. `Pop` waits while the queue is empty and open, returns `Job{}, false` when empty *and* closed, otherwise removes the oldest job and signals `notFull`.
4. `Close` is idempotent, marks the queue closed, and `Broadcast`s on both conditions.

Every `Wait` must sit inside a `for` loop that re-checks the predicate.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  q := NewQueue(2); q.Push(Job{ID: "a"}); q.Pop()
Output: Job{ID: "a"}, true
```

**Example 2:**

```
Input:  q := NewQueue(2); q.Close(); q.Push(Job{ID: "a"})
Output: false
```

**Example 3:**

```
Input:  q := NewQueue(2); q.Push(Job{ID: "a"}); q.Close(); q.Pop()
Output: Job{ID: "a"}, true   // a closed queue still drains
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **sync.Cond** | `Wait` atomically unlocks the mutex and sleeps, and re-locks before returning. |
| 2 | **`for`, never `if`** | A woken goroutine holds no promise the predicate is still true — another goroutine may have raced in. |
| 3 | **Signal vs Broadcast** | One slot freed wakes one waiter; a state change that invalidates *every* waiter's predicate (close) needs `Broadcast`. |
| 4 | **Two Conds, one mutex** | Separate wait sets stop producers from waking producers. |
| 5 | **Drain-on-close** | The close predicate is "empty *and* closed", not "closed". |

## Hint

`sync.NewCond(&q.mu)` — both conds take the *same* mutex, and the mutex must be the queue's own field, not a copy. `Close` must `Broadcast`: a `Signal` there would leave every other blocked worker asleep forever.

## Validate

```bash
make verify
go test -race ./...
```
