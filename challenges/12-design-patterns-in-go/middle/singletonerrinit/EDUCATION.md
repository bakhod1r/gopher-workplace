# Initialisation That May Fail

## Intuition

`sync.Once` encodes "run this exactly once", not "run this until it works". A
`Do` that returns an error still counts as done, and there is no supported way to
un-do it — copying or reassigning a `Once` is itself a bug. So a retryable singleton
goes back to a mutex.

The shape is the classic lazy-init critical section: take the lock, check whether the
instance exists, build it if not, assign, return. Holding the lock *across* the build
is what makes concurrent callers cooperate — the second goroutine waits and then finds
the instance already there.

## Approach

1. `Get`: lock, `defer` unlock.
2. Return `instance` immediately when it is non-nil.
3. Otherwise call `open()`; on error return `(nil, err)` with `instance` still nil.
4. On success assign `instance` and return it.
5. `Reset`: lock and set `instance` to nil.

## Solution

```go
func Get() (*Pool, error) {
	mu.Lock()
	defer mu.Unlock()

	if instance != nil {
		return instance, nil
	}

	p, err := open()
	if err != nil {
		return nil, err
	}
	instance = p
	return instance, nil
}

func Reset() {
	mu.Lock()
	defer mu.Unlock()
	instance = nil
}
```

## Walkthrough

With an empty DSN, `open` fails, `instance` stays nil, and the caller gets
`ErrNoDSN`. Setting a DSN and calling again re-enters the same path — `Attempts` goes
to 2 — and this time the assignment happens. From then on the `instance != nil` check
short-circuits: changing the DSN afterwards has no effect, and `Attempts` never moves.

Under 32 concurrent goroutines, one wins the lock and opens; the rest block, then take
the fast path. One attempt, one pool, no races — the same guarantees `sync.Once` would
have given, with retry added.

## Pitfalls

- `once.Do(func() { instance, err = open() })`: the first failure is permanent, and
  the error has to be stashed in a package variable to be reported at all.
- Releasing the lock before calling `open` "to keep the critical section short" —
  two goroutines then both see nil and both open.
- Double-checked locking with an unsynchronised first read: a data race, and the
  detector will say so.
- `Reset` writing `instance = nil` without the lock, racing with `Get`.
- Caching the error alongside the instance and returning it forever, which is
  `sync.Once` behaviour with extra steps.
- Returning a non-nil pool together with an error, so a caller ignoring the error
  gets a half-built object.
