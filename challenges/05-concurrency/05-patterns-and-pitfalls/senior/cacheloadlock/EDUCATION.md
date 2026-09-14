# Profile Cache Warm-Up

## Intuition

Go's `sync.Mutex` is not reentrant, and that is a design decision rather than an omission: reentrancy hides exactly the question you need to answer, which is whether the invariant the lock protects currently holds. Locking `mu` and then calling `cached`, which locks `mu` again, is a goroutine waiting for itself. It never returns.

Every function that touches shared state needs one documented rule — *takes the lock* or *called with the lock held* — and `cached` has already chosen the first.

## Approach

1. Call `cached(id)` *before* taking the lock; it manages the mutex itself.
2. Take the lock only around the load-and-store, so the map write stays protected.
3. Re-check inside the critical section is not required by the tests, but note that without it two workers can both miss and both load the same ID — see the pitfalls.

## Solution

```go
// Package cacheloadlock — Gopher Workplace challenge.
package cacheloadlock

import "sync"

// WarmProfiles fills the profile cache for every requested user ID using a
// pool of loaders. A key that is already cached is not loaded again, so the
// origin sees each ID at most once.
//
// The cache map is guarded by one mutex, and the lookup helper takes that
// mutex itself.
//
// Examples:
//
//	WarmProfiles(["u1" "u2"], 2, load) => {"u1":"p:u1" "u2":"p:u2"}
//	WarmProfiles(["u1" "u1"], 2, load) => {"u1":"p:u1"}
//	WarmProfiles(nil, 2, load)         => {}
func WarmProfiles(ids []string, workers int, load func(id string) string) map[string]string {
	profiles := make(map[string]string)
	if len(ids) == 0 {
		return profiles
	}
	if workers < 1 {
		workers = 1
	}

	var mu sync.Mutex

	// cached reports whether an ID is already in the cache. It takes the lock
	// itself, because callers elsewhere in the package use it unlocked.
	cached := func(id string) bool {
		mu.Lock()
		defer mu.Unlock()
		_, ok := profiles[id]
		return ok
	}

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, id := range ids {
			jobs <- id
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				if cached(id) {
					continue
				}
				profile := load(id)

				mu.Lock()
				profiles[id] = profile
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return profiles
}
```

## Walkthrough

- Every case wedges in the broken version, including `two_ids`: the first worker locks `mu`, calls `cached`, and blocks on its own lock. The bounded `warm` helper turns that into a named failure instead of a hung test binary.
- With the fix, `cached` is called with no lock held, so it acquires and releases cleanly; the write is then done under its own short critical section.
- `TestWarmProfilesLoadsEachIDOnce` requests 200 IDs three times each and asserts the cache contents. The duplicate requests exercise the skip path, which is the branch the original code could never reach.
- Note that `load` runs *outside* the lock. That is deliberate: it is the slow call, and holding a global cache lock across it would serialise all six loaders.

## Pitfalls

- "Fixing" it with a second, non-locking `cachedLocked` helper and keeping the outer lock: correct, and now `load` runs under the lock — one origin fetch at a time.
- Reaching for a recursive mutex: Go does not have one, and the workarounds all lose the invariant the lock exists to protect.
- Checking then loading without re-checking under the lock: two workers can both miss for the same ID and both call the origin. Harmless here — the value is identical — but it is why real single-flight caches re-check inside the critical section or share an in-flight future.
- `defer mu.Unlock()` inside the loop body: it defers to the end of the *function*, so the lock is held for the rest of the worker's life.
