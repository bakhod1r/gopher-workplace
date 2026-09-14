# Check, Then Build Anyway

## Intuition

The code checks `instance != nil` without the lock, and then — having failed that
check — takes the lock and builds **unconditionally**. Nothing re-examines the
instance once the lock is held, so every goroutine that got past the first check
constructs its own cache, and each assignment overwrites the last.

That is two separate defects wearing one shape: a data race on `instance` (an
unsynchronised read concurrent with a write), and a lost-update bug (writes made
into a cache that is then replaced simply disappear).

Sequentially it looks perfect: the first call builds, every later call takes the fast
path. The window only opens when several goroutines are inside `Get` at once.

## Approach

1. Take the lock first.
2. Check `instance == nil` **under** the lock and build only then.
3. Return the instance.

## Solution

```go
func Get() *Cache {
	mu.Lock()
	defer mu.Unlock()

	if instance == nil {
		instance = newCache()
	}
	return instance
}
```

`sync.Once` says the same thing with no way to get the ordering wrong:

```go
var once sync.Once

func Get() *Cache {
	once.Do(func() { instance = newCache() })
	return instance
}
```

— but a `Once` cannot be reset, so it would remove the `Reset` this package exposes
for tests.

A genuine double-checked fast path is possible with `atomic.Pointer[Cache]`: an
atomic load outside the lock, then the same nil check under it. That is worth the
complexity only when the lock is measurably hot.

## Walkthrough

Sixty-four goroutines wait on a channel and are released together. All of them read
`instance` as nil, all queue on the mutex, and each in turn builds a cache and
assigns it — `Builds()` comes back as a number well above 1, and the goroutines hold
different `ID`s. With the check moved inside the lock, the first goroutine builds and
the other sixty-three find a non-nil instance and return it.

`TestConcurrentWritesReachOneCache` shows the user-visible damage: a `Put` into cache
3 is invisible once cache 7 becomes the instance.

## Pitfalls

- Keeping the unlocked fast path and adding the check inside the lock: the double
  build is fixed, the data race on the plain `*Cache` read is not.
- Making `instance` a `sync.Mutex`-free `atomic.Pointer` but still building outside
  the lock — two builds, one discarded.
- Using `sync.RWMutex` and doing the check under `RLock`, then upgrading: `RWMutex`
  cannot be upgraded, and the window between unlock and lock is the same bug.
- Deciding the race is benign because "both caches are valid" — the writes are not.
- Testing with goroutines started in a loop without a common start signal, which
  usually serialises them enough to hide the window.
