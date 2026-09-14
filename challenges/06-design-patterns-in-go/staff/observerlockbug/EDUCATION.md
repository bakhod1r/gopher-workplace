# Notifying Under the Lock

## Intuition

`Notify` holds `s.mu` for the whole delivery, so every observer runs with the
subject's lock held. The moment one of them calls `Attach` or `Count`, that call
tries to take the same non-reentrant mutex on the same goroutine — and blocks
forever, holding the lock it is waiting for.

The rule this violates is the general one for callbacks: *never call code you do not
control while holding a lock*. The lock exists to protect the observer slice, and the
slice can be released long before the observers run.

## Approach

1. Take the lock, copy the observer slice, release the lock.
2. Iterate the copy outside the critical section.
3. The copy also gives the documented semantics: observers attached during delivery
   are not in it, so they wait for the next event.

## Solution

```go
func (s *Subject) Notify(event string) {
	s.mu.Lock()
	snapshot := append([]Observer(nil), s.observers...)
	s.mu.Unlock()

	for _, o := range snapshot {
		o.OnEvent(event)
	}
}
```

## Walkthrough

`s.Attach(ObserverFunc(func(string) { s.Attach(later) }))` then `s.Notify("x")`:
with the bug, `Notify` holds the mutex, the observer calls `Attach`, `Attach` blocks
on `s.mu.Lock()`, and nothing can ever release it — the test's one-second deadline
turns that hang into a failure.

With the snapshot, the lock is already released when the observer runs, so its
`Attach` proceeds normally. It appends to `s.observers`, which the running delivery
does not read — the loop is walking its own copy — so the late observer picks up the
next event instead of the current one.

The derived-event test exercises the same property for re-entrant `Notify`: the inner
call takes the lock, copies, releases, and delivers, all while the outer delivery is
in progress.

## Pitfalls

- Switching to `sync.RWMutex` and holding `RLock` during delivery: `Attach` still
  blocks, and a writer waiting behind it blocks new readers too.
- Copying the slice header only (`snapshot := s.observers`): the header is copied but
  a concurrent `Attach` that grows the slice in place can still race on the array.
- Releasing the lock but iterating `s.observers` anyway, which reintroduces the race
  the lock was there to prevent.
- Trying to build a reentrant mutex with goroutine ids — Go deliberately has no such
  thing, and it hides the design problem.
- Delivering asynchronously to "avoid the lock": that changes `Notify`'s contract,
  which here is synchronous delivery.
