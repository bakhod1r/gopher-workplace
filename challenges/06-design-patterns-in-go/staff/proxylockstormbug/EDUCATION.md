# One Reader At A Time

## Intuition

The type already holds the right lock. `Get` takes the wrong half of it:

```go
c.mu.Lock()
defer c.mu.Unlock()
```

`sync.RWMutex` offers two doors. `Lock` is the writer's door: it excludes
everybody, readers included. `RLock` is the reader's door: any number of readers
pass through together, and only a writer is kept out. `Get` neither mutates the
map nor publishes anything — it looks up a key and copies bytes — so it belongs
behind `RLock`. Taking `Lock` instead makes every reader a writer as far as the
mutex is concerned, and a hot path where only one caller may proceed at a time is
a global serialisation point for the whole service.

Nothing about the results is wrong, which is what makes it survive. Every unit
test passes. Every value is correct. Correctness under concurrency and
*throughput* under concurrency are different properties, and only the second one
is broken. The symptom is a curve that does not bend: add cores, and the extra
cores park on a mutex they never needed. `Len` and `Keys` in the same file take
`RLock` correctly, which is the tell — the author knew the distinction and the
hot path is the one place it was missed.

Note what the lock is genuinely there for. The stored blob is copied *inside* the
critical section, so a concurrent `Set` replacing that entry cannot tear the bytes
the caller is copying. Readers need protection from writers. They have never
needed protection from each other.

## Approach

1. Ask what `Get` actually does to the shared state: it reads. Nothing more.
2. Compare it with `Len` and `Keys`, which read the same map behind `RLock`.
3. Swap `Lock`/`Unlock` for `RLock`/`RUnlock`.
4. Leave the copy where it is — inside the critical section — so writes still
   cannot tear a read.

## Solution

```go
	c.mu.RLock()
	defer c.mu.RUnlock()
```

## Walkthrough

`TestReadersRunConcurrently` is the dial. One goroutine per core (capped at 8)
calls `Get` in a tight loop while the test watches `PeakConcurrentReads()`, the
gauge the cache maintains around its own read path. Under the bug the gauge sits
at exactly 1 for the full five-second deadline — 174 627 reads served, never two
at once — and the failure names the 7 cores that spent the whole run queueing.
With `RLock` the gauge passes 2 within the first handful of reads and the test
finishes in about ten milliseconds, typically logging a peak of 8: every reader
inside the cache simultaneously.

A stopwatch would have been the wrong instrument here. On this machine the 32 KiB
copy each read performs is bandwidth- and allocator-bound, so the parallel wall
clock barely improves even once the lock is correct — the elapsed time measures
the memory system, not the contention. The gauge measures the thing the bug
actually breaks, and it gives the same answer on a laptop and on a loaded CI box.

`TestConcurrentReadsAndWrites` and `TestWritesStayExclusive` keep the fix honest
in the other direction: 200 writes race 8 readers, and every blob a reader
observes must be uniform. Deleting the lock instead of relaxing it fails here, and
under `-race` it fails loudly.

`TestManyReadersDoNotStarveAWriter` covers the last worry. Go's `RWMutex` blocks
*new* readers once a writer is waiting, so the refresher gets in promptly even
under a continuous reader flood — an unconditional reader admission policy would
not.

## Pitfalls

- **The bug:** `Get` takes `Lock` instead of `RLock`. **The fix:** the reader's
  door — `RLock`/`RUnlock`.
- Removing the lock from `Get` entirely: a map read concurrent with a map write is
  `fatal error: concurrent map read and map write`, which no `recover` catches.
- Taking `RLock`, releasing it, and *then* copying the blob: the entry is
  unprotected for the copy and a `Set` tears it. The copy is why the critical
  section has a body at all.
- Writing to any shared field under `RLock`. A plain `c.reads++` there is a data
  race between readers — which is why the counters in this cache are
  `atomic.Int64` and not plain ints.
- Mismatching the pairs — `RLock` with `Unlock`, or `Lock` with `RUnlock`. It
  compiles, and it corrupts the mutex's internal state.
- Reaching for `sync.Map`: it is tuned for disjoint keys and append-mostly
  workloads, and swapping the whole data structure is a much larger change than
  the one word this needs.
- Assuming `RWMutex` is always the faster choice. For a critical section of a few
  nanoseconds its bookkeeping costs more than a plain `Mutex`; it pays off when
  readers are many and the section does real work, as here.
- Treating "all the tests pass" as proof the concurrency is right. This code was
  always correct — it was never parallel.
