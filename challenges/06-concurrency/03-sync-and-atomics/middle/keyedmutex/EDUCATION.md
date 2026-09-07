# Reference-Counted Per-Key Locking

## Intuition

A mutex expresses "these operations must not overlap". A *keyed* mutex expresses something more precise: "these operations must not overlap **if they touch the same thing**". Getting the second one right is most of what scaling a stateful service means — a global lock is correct and useless, because it invents a dependency between customers who have nothing to do with each other.

The implementation is two levels of locking, and the whole difficulty is in the seam between them. The registry lock is held for microseconds, only to find or create an entry. The key lock is held for as long as the caller's work takes. The reference count is what stops the registry from either leaking entries or freeing one that someone is still using — and it must be incremented *before* the registry lock is released, so there is no instant where the entry looks unused while a caller is on its way to lock it.

## Approach

1. `NewLocker`: `&Locker{locks: make(map[string]*keyLock)}`.
2. `Do`, phase one: `l.mu.Lock()`; look up `key`; if absent, `kl = &keyLock{}` and insert it; `kl.refs++`; `l.mu.Unlock()`.
3. Phase two: `kl.mu.Lock()`, bump the `held` gauge, run `f` with `defer kl.mu.Unlock()` and `defer l.held.Add(-1)` so a panic still releases both.
4. Phase three: `l.mu.Lock()`; `kl.refs--`; `if kl.refs == 0 { delete(l.locks, key) }`; `l.mu.Unlock()`.

## Solution

```go
func NewLocker() *Locker {
	return &Locker{locks: make(map[string]*keyLock)}
}

func (l *Locker) Do(key string, f func()) {
	l.mu.Lock()
	kl, ok := l.locks[key]
	if !ok {
		kl = &keyLock{}
		l.locks[key] = kl
	}
	kl.refs++
	l.mu.Unlock()

	kl.mu.Lock()
	l.held.Add(1)
	func() {
		defer kl.mu.Unlock()
		defer l.held.Add(-1)
		f()
	}()

	l.mu.Lock()
	kl.refs--
	if kl.refs == 0 {
		delete(l.locks, key)
	}
	l.mu.Unlock()
}
```

## Walkthrough

Eight keys, forty goroutines per key, all incrementing their key's counter:

- All 320 goroutines briefly serialise on the registry mutex — but only to touch a map, so the section is nanoseconds long. Eight `keyLock`s are created; the rest of the callers find the existing entry and bump `refs`.
- Now the eight keys proceed *in parallel*, each internally serialised by its own mutex. Every `balances[k]++` for a given `k` happens with that key's lock held, so all forty increments land: the counters end at exactly 40.
- The test writes to distinct slice elements per key, so the only way to produce a race is to let two goroutines share a key — which is precisely what the puzzle must prevent. `-race` turns "we lost an update" into a hard failure.

`TestLockerDifferentKeysRunConcurrently` is the counter-test. Goroutine A enters `Do("key-a")` and will not return until B is inside `Do("key-b")`; B will not proceed until A is inside. With a genuine per-key lock both are inside at once and the test finishes instantly. With one global mutex it deadlocks — which is the point: the test cannot be passed by a lock that is merely *correct*.

And `Keys()` is 0 at the end of every test. The registry is empty again after 960 distinct keys in `TestLockerManyDistinctKeys`, which is what makes this safe to run against a real, unbounded key space.

## Pitfalls

- **Holding the registry mutex while `f` runs.** Every key in the service now waits behind one caller's arbitrary work — a global lock with extra steps.
- **Incrementing `refs` after unlocking the registry.** The gap lets another goroutine drop the count to zero and delete the entry; the next caller creates a *fresh* mutex for the same key, and two goroutines run that key at once. The bug is rare, timing-dependent, and corrupts data.
- **Storing `keyLock` by value in the map.** `l.locks[key]` returns a copy; locking the copy protects nothing. It must be a pointer, and `go vet` flags the copy.
- **Never deleting entries.** Correct and simple, and it leaks one mutex per key the service has ever seen — invisible in tests, fatal in production.
- **Deleting when `refs == 0` without holding the registry lock**, or checking `refs` outside it. `refs` is plain-`int` state guarded by that mutex.
- **Unlocking `kl.mu` without `defer`.** A panic inside `f` leaves the key permanently locked, and every later request for that customer hangs forever.
- **Using `sync.Map` for the registry.** It has no atomic "find-or-create-and-increment", so you would need a lock anyway — and `LoadOrStore` alone cannot make the refcount safe.
