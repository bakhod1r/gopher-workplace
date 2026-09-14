# Compute It Once, For Everyone

## Intuition

`sync.Once` gives more than mutual exclusion: it guarantees that everything the first caller wrote is visible to everyone who returns from `Do`. That is what makes reading the fields afterwards safe with no lock at all.

## Approach

1. Call `l.once.Do` with a closure that assigns `l.val` and `l.err` from `l.load()`.
2. Return `l.val, l.err`.

## Solution

```go
import "sync"

// Lazy computes a value on first use and caches it.
type Lazy struct {
	once sync.Once
	load func() (string, error)
	val  string
	err  error
}

// New returns a Lazy backed by load.
func New(load func() (string, error)) *Lazy {
	return &Lazy{load: load}
}

// Get returns the value produced by the loader, computing it at most
// once however many goroutines call concurrently.
//
// Both the value and the error are cached: a failing loader is not retried,
// so every caller sees the same outcome.
//
// Examples:
//
// 	l := New(load); l.Get() twice => load ran once
func (l *Lazy) Get() (string, error) {
	l.once.Do(func() {
		l.val, l.err = l.load()
	})
	return l.val, l.err
}
```

## Walkthrough

`Do` runs the function even if it fails, and never runs it again — so storing the error is the only way later callers learn what happened.

## Pitfalls

- Checking a `done` boolean before taking a lock, which is a data race no matter how it is ordered.
- Calling `Do` again on failure to retry; `sync.Once` will not run the function a second time.
- Returning from inside the closure, which returns from the closure rather than from `Get`.
