# Latency Window

## Intuition

"It returns a copy" answers a different question. Copying protects the *caller* from later mutation; it does nothing about the read itself, which walks memory another goroutine is actively rewriting. The unsafe part is not the returned slice — it is the act of reading the window without the lock.

## Approach

1. Note that `Record` holds `w.mu` while it shifts and appends.
2. `Recent` reads `w.samples` — the same state — with no lock.
3. Take the mutex for the length read and the copy, then release it.

## Solution

```go
func (w *Window) Recent() []int64 {
	// CHANGE CODE BELOW THIS LINE
	w.mu.Lock()
	defer w.mu.Unlock()

	out := make([]int64, len(w.samples))
	copy(out, w.samples)

	return out
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

Under the pressure test the estimator reads while sixteen goroutines record. The eviction path shifts the backing array with `copy` and then re-slices, so an unsynchronised reader can observe a length that no longer matches the data, a slot mid-shift, or — because the append may reallocate — a data pointer from one moment with a length from another. `-race` reports it immediately. Holding the mutex for the read makes the length and the bytes a single consistent snapshot; the copy is still made under the lock, so the caller keeps a private slice and the critical section stays short.

## Pitfalls

- Returning `w.samples` directly under the lock: the caller then holds a slice the writer keeps mutating after the lock is released.
- Taking the lock only around `len(w.samples)` and copying outside it — the length is now stale and the copy still races.
- Switching to `RWMutex` and using `RLock` here: correct and better for a read-heavy window, but `Record` must keep the exclusive lock.
- Allocating the copy inside the critical section is fine here; if the window were huge you would copy into a caller-provided buffer instead.
