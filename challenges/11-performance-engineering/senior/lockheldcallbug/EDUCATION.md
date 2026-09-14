# The Metrics Registry Deadlocks On Its Own Observer

## Intuition

The critical section only needs to cover the map write and the read of the observer slice. Extending it over the callbacks hands control of your lock to code you did not write — and `sync.Mutex` is not reentrant, so an observer that touches the registry blocks forever on a lock its own goroutine already holds.

## Approach

1. Unlock as soon as the shared state has been read.
2. Call the observers afterwards, from the local copy.

## Solution

```go
r.mu.Unlock()
for _, fn := range observers {
	fn(name)
}
```

## Walkthrough

`observers := r.observers` is already taken under the lock, so the loop does not need it. Moving the unlock above the loop makes the reentrant `Get` succeed. Note the subtlety this leaves: between the unlock and the callback another goroutine may have changed the counter, so an observer can see a value newer than the one that triggered it. If observers need the exact value, pass it as an argument taken under the lock rather than letting them read it back.

## Pitfalls

- `defer r.mu.Unlock()` with the callbacks in the body — the tidy-looking version of the same bug.
- Reaching for a "recursive mutex"; the design problem is the call-out, not the lock's semantics.
- Iterating `r.observers` directly after unlocking, which races with `Observe` appending to it — the local copy is what makes the release safe.
