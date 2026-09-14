# A Singleton With a Test Hook

## Intuition

`sync.Once` is the idiomatic lazy singleton right up to the moment you need to undo
it. There is no `once.Reset()`, and assigning a fresh `Once` over the old one races
with any goroutine currently inside `Do`. A mutex plus a nil check expresses the same
lazy initialisation and can be reversed.

The second idea is ownership. `Reset` drops the *package's* reference; a caller that
already holds the registry still holds a perfectly good object. That is what makes
`Reset` safe to call while other goroutines are mid-request — nobody's pointer is
invalidated, they simply belong to the previous generation.

## Approach

1. Declare `mu sync.Mutex` and `instance *Registry`.
2. `Get`: lock, build when nil, return the instance.
3. `Reset`: lock, set the instance to nil.
4. Keep `build()` inside the critical section so concurrent callers build once.

## Solution

```go
var (
	mu       sync.Mutex
	instance *Registry
)

func Get() *Registry {
	mu.Lock()
	defer mu.Unlock()

	if instance == nil {
		instance = build()
	}
	return instance
}

func Reset() {
	mu.Lock()
	defer mu.Unlock()
	instance = nil
}
```

## Walkthrough

`TestHeldRegistryKeepsWorking` is the interesting one. `held := Get()` captures
generation 1 and enables `beta` on it. `Reset()` sets the package variable to nil, but
`held` still points at the old registry — it keeps its flags and its own mutex. The
next `Get` builds generation 2 with the defaults, so the two disagree, exactly as
intended.

`TestConcurrentGetAndReset` runs eight readers against a resetting goroutine. Because
both operations take `mu`, a `Get` either sees a live instance or builds one; it can
never observe the nil that `Reset` writes.

Note the two independent locks: `mu` guards which registry is current, while
`Registry.mu` guards that registry's map. Conflating them would serialise every flag
read behind the singleton lock.

## Pitfalls

- `once = sync.Once{}` in `Reset`: a data race with any concurrent `Do`, and
  `go vet` flags copying a `Once`.
- Resetting by mutating the existing registry (`clear(r.flags)`) — callers holding it
  suddenly lose their state.
- `Reset` writing `instance = nil` without the lock, which races with `Get`'s read.
- Reading `instance` outside the lock as a fast path, which is the classic
  double-checked locking bug unless the field is atomic.
- Building outside the critical section, so two concurrent first-callers build two
  registries and one is silently discarded.
- Exposing `Reset` in a way production code can call by accident — in a real package
  it belongs in an `export_test.go` or behind a build tag.
