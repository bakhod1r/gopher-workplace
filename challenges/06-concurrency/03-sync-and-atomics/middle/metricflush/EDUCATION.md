# Double-Buffered Metric Windows

## Intuition

Double buffering removes contention by removing *sharing*: after the swap, the exporter is the only goroutine that should be touching the old window, so it can take as long as it likes. `atomic.Pointer.Swap` is what makes the changeover indivisible — there is no instant where two exporters could both claim the same buffer, and no instant where the current window is missing.

The subtlety is that "should be" is doing real work in that sentence. A recorder's access is two steps — load the pointer, then lock the window — and a swap can happen in between. That goroutine is holding a pointer to a buffer the exporter has already emptied and abandoned. Its increment would vanish silently: no race report, no error, just a metric that is quietly 0.3% low.

The fix is the general one for "my snapshot may be stale": make the object able to say so. The window carries a `closed` flag, set under its own mutex by the exporter. A recorder that finds it set knows its pointer is stale, drops it, and starts over. Because the flag is written and read under the same mutex, there is no gap: the recorder is either inside the lock before the exporter (counted) or after it (told to retry).

## Approach

1. `NewCollector`: `c.cur.Store(newWindow())`.
2. `Record`: reject `n <= 0`. Loop: `w := c.cur.Load()`; `w.mu.Lock()`; if `w.closed`, `w.mu.Unlock()` and `continue`; else `w.counts[name] += n`, `w.mu.Unlock()`, `c.recorded.Add(n)`, `return`.
3. `Flush`: `old := c.cur.Swap(newWindow())`; `c.flushes.Add(1)`; `old.mu.Lock()` with `defer Unlock`; `old.closed = true`; copy `old.counts` into a fresh map and return it.

## Solution

```go
func NewCollector() *Collector {
	c := &Collector{}
	c.cur.Store(newWindow())
	return c
}

func (c *Collector) Record(name string, n int64) {
	if n <= 0 {
		return
	}
	for {
		w := c.cur.Load()
		w.mu.Lock()
		if w.closed {
			// Flush swapped this window out between the Load and the Lock.
			w.mu.Unlock()
			continue
		}
		w.counts[name] += n
		w.mu.Unlock()
		c.recorded.Add(n)
		return
	}
}

func (c *Collector) Flush() map[string]int64 {
	old := c.cur.Swap(newWindow())
	c.flushes.Add(1)

	old.mu.Lock()
	defer old.mu.Unlock()
	old.closed = true
	out := make(map[string]int64, len(old.counts))
	for name, v := range old.counts {
		out[name] = v
	}
	return out
}
```

## Walkthrough

Thirty-two recorders drive 1,600 increments while an exporter flushes in a tight loop. The test sums every flushed map plus a final sweep and asserts the total is exactly 1,600 — a conservation law that catches both loss and duplication.

Trace the dangerous interleaving:

1. Recorder R executes `w := c.cur.Load()` and gets window W1. It is then descheduled.
2. Exporter E calls `Flush`. `Swap` installs W2 and hands E the W1 pointer. E locks W1, sets `closed`, copies its counters, unlocks.
3. R resumes and locks W1 — which is now closed. Without the flag it would add its increment to a buffer that has already been reported and will never be read again: one lost increment, invisible forever.
4. With the flag, R unlocks, loops, loads W2 (the live window), and adds there. Nothing is lost.

The reverse order is safe by construction: if R gets the lock first, E blocks on `old.mu.Lock()` until R is done, and R's increment is in the copy.

`TestCollectorManyFlushers` runs four exporters at once. `Swap` guarantees each one gets a *different* old window, so no increment is ever counted twice — which is the other half of conservation.

## Pitfalls

- **No `closed` flag.** The lost-update window between `Load` and `Lock` is small and utterly real; under load the totals drift low and no test that runs single-threaded will ever show it.
- **Setting `closed` before or after the lock** rather than inside it. Outside the mutex it is a data race, and it reopens the very gap it was meant to close.
- **`c.cur.Load()` followed by `c.cur.Store(newWindow())`** instead of `Swap`. Two exporters can both read the same window and then both report its contents — every increment counted twice.
- **Returning `old.counts` directly.** The map escapes while the exporter still holds a reference; a copy costs one allocation per minute and removes the whole class of aliasing bugs.
- **One mutex on the Collector instead of one per window.** Then the swap and the recording contend again, and the double buffering buys nothing.
- **Calling `c.recorded.Add(n)` inside the retry loop before the write succeeds.** A retried increment would be counted twice in the running total while appearing once in the windows.
- **Making `counts` a `sync.Map` to avoid the per-window mutex.** You then cannot atomically snapshot-and-close it, which is exactly the operation `Flush` needs.
