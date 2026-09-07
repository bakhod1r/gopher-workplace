# Hit Counter

## Intuition

`sync.Map` promises that each individual operation is safe. It does not promise that a sequence of operations is atomic — and "read the counter, add one, write it back" is three operations with two windows in the middle.

Two goroutines both `Load` 7, both compute 8, both `Store` 8. One hit vanishes, with no data race for the detector to report, because every access went through a safe API. This is why lock-free counters are stored *behind* the map: the map entry is a pointer installed once, and the increment happens on the atomic it points at.

## Approach

1. `LoadOrStore(key, new(atomic.Int64))` — installs a fresh counter only if the key is new, and returns whichever counter won the race.
2. `Add(1)` on the returned counter: a single atomic read-modify-write that cannot lose an increment.
3. The map itself is written at most once per key, which is what keeps `sync.Map` fast here.

## Solution

```go
func (c *Counter) Hit(key string) {
	v, _ := c.m.LoadOrStore(key, new(atomic.Int64))
	v.(*atomic.Int64).Add(1)
}
```

## Walkthrough

- The sequential table tests all pass with the bug: with one goroutine there is no window to lose an update in.
- `TestConcurrentHitsAreNotLost` runs 32 goroutines × 256 hits across 4 keys. The buggy version reliably reports a total well below 8192, and the failure message states how many hits were lost.
- Note what `LoadOrStore` does when two goroutines race on a brand-new key: both allocate a counter, exactly one is installed, and both then `Add` to the installed one. The loser's allocation is simply garbage.
- `Total` and `Count` read the counters atomically, so the assertions themselves are race-free.

## Pitfalls

- Assuming "concurrency-safe map" means "safe counter" — it means safe *map*.
- Storing a plain `int64` value in the map and mutating a copy: `v.(int64)++` does not even compile, and the `Load`/`Store` version silently loses updates.
- Using `CompareAndSwap` on the map in a retry loop: correct, but far more code than storing a pointer to an atomic.
- Guarding the whole thing with a mutex: also correct, and it throws away the reason `sync.Map` was chosen.
