# Configuration Load Stampede

## Intuition

The guard reads `loaded`, releases the lock, and *then* decides whether to load. Every caller that arrives before the first one finishes reads `false`, and all sixty-four hit the origin. The value each of them ends up with is correct — the defect costs nothing in correctness and everything in load.

This is check-then-act, the most common shape of concurrency bug there is: a decision made under a lock, acted on after releasing it.

## Approach

1. Replace the hand-rolled guard with `sync.Once`, which is built for exactly this.
2. `once.Do(func() { value = load() })` — the first caller runs the function, and every other caller *blocks inside `Do`* until it has returned, so they all see the finished value.
3. Read `value` after `Do` returns: `Once` provides the happens-before edge, so no additional lock is needed.

## Solution

```go
// Package initstampede — Gopher Workplace challenge.
package initstampede

import "sync"

// LoadConfig serves the process-wide configuration to callers concurrent
// requests, loading it from the origin the first time it is needed.
//
// The load is expensive and rate-limited by the config service, so it must
// happen exactly once however many requests arrive together — the classic
// start-up stampede.
//
// It returns one value per caller; every caller sees the same configuration.
//
// Examples:
//
//	LoadConfig(1, load)  => ["cfg"]
//	LoadConfig(64, load) => 64 copies of "cfg", load called once
//	LoadConfig(0, load)  => []
func LoadConfig(callers int, load func() string) []string {
	if callers < 1 {
		return []string{}
	}

	var once sync.Once
	var value string

	out := make([]string, callers)

	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			once.Do(func() {
				value = load()
			})
			out[i] = value
		}(i)
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- `single_caller` and `three_callers` pass in both versions, because they never check *how many times* the origin was called — only what came back.
- `TestLoadConfigLoadsOnce` releases everybody as soon as a second caller is inside `load`, so the broken version records 64 calls immediately and fails with that number. The fixed version never gets a second caller in there: the other 63 are parked inside `once.Do`, the gate is never closed, and the single load waits out its 150 ms bound.
- The blocking behaviour of `Once.Do` is the part people forget: it is not "run this at most once", it is "run this once and make everyone else wait for it", which is exactly what a stampede guard needs.
- Reading `value` immediately after `Do` is safe for the same reason — `Do` establishes the ordering.

## Pitfalls

- Keeping the manual guard but holding the lock across `load`: also correct, and it is what `sync.Once` does for you with less code and no chance of an early unlock.
- Using an `atomic.Bool` instead of the mutex: still check-then-act, still a stampede — atomics make the read safe, not the decision.
- Caching a *failed* load: `Once` runs the function once whether it succeeded or not, so a load that can fail needs a different primitive.
- Testing with a `load` that returns instantly: the window closes before the second caller arrives, and the bug looks fixed.
