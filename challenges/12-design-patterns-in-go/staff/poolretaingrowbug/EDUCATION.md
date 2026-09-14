# The Pool Is the Leak

## The bug

`Put` parks whatever it is handed:

```go
b.Reset()
p.mu.Lock()
defer p.mu.Unlock()
p.free = append(p.free, b)
```

`Reset` sets `len` to 0 and keeps `cap`, which is the point — for ordinary
buffers. For the 4 MiB buffer that one export grew, it means the pool now holds 4
MiB of live, reachable, unusable-by-anyone-else memory, permanently.

`MaxRetain` is declared, documented and never read.

## Why it looks correct

This is the textbook `Put`, and the retention it performs is the *feature* for
99% of the traffic. Nothing about the code distinguishes the good case from the
bad one, because the difference is not in the code — it is in the size
distribution of the workload.

None of the usual signals fire. The memory is reachable, so no leak detector cares.
`Idle` is small — one or two buffers — so the pool looks healthy; nobody thinks to
multiply that count by the capacity of the largest one. Allocation profiles look
*better* than before, because the giant allocation now happens once instead of
per export.

What you get instead is a slow ratchet: RSS steps up whenever a bigger request
arrives and never steps back down. It correlates with nothing in the request rate
graph, and it survives every restart just long enough to be blamed on the last
deploy.

## The fix

Consult the ceiling before parking:

```go
func (p *Pool) Put(b *Buffer) {
	if b == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if cap(b.Data) > MaxRetain {
		p.discards++
		return
	}
	b.Reset()
	p.free = append(p.free, b)
}
```

The dropped buffer becomes garbage the moment the caller lets go of it, and the
next request allocates a fresh small one — a cost paid once per rare large
request, instead of memory held for the life of the process.

Two details: compare on `cap`, not `len` (after `Reset` the length is 0 for
everything), and use `>` so a buffer of exactly `MaxRetain` is still worth
keeping.

## Walkthrough

`TestRetainedMemoryStaysBounded` runs the real shape: 200 requests, one in twenty
of them 4 MiB. With the bug, the first big request's buffer is parked and every
subsequent request reuses it — so `RetainedBytes` reports megabytes and the pool
has effectively pinned the peak. With the fix, the big buffer is discarded each
time and the pool settles at a few kilobytes.

`TestWarmBorrowStillDoesNotAllocate` is the counterweight, and it is why the fix
cannot be "stop pooling". Ordinary borrows must remain allocation-free; only the
outliers are refused.

`TestBufferAtTheLimitIsKept` pins the boundary. `>=` instead of `>` would discard
exactly the buffer the limit was chosen to allow, and the pool would spend its
life re-allocating at the size it was tuned for.

`TestEveryParkedBufferIsWithinTheLimit` drains the pool and checks each buffer
individually — a useful invariant to assert directly, because the aggregate can
look fine while one enormous buffer hides among small ones.

## Pitfalls

- Checking `len(b.Data)` instead of `cap(b.Data)` — after `Reset` the length is
  always 0, so nothing is ever discarded.
- Shrinking in place (`b.Data = b.Data[:MaxRetain]`) and parking it anyway: a
  re-slice keeps the *original* array, so the 4 MiB is still retained.
- `b.Data = make([]byte, 0, MaxRetain)` before parking: correct on memory, but it
  allocates on every oversized return; dropping is cheaper and simpler.
- Capping the *number* of parked buffers instead of their size: one 4 MiB entry
  still pins 4 MiB.
- Counting a nil `Put` as a discard, which makes the metric useless for spotting
  real outlier traffic.
- Incrementing `discards` outside the lock, or resetting the buffer before
  deciding — harmless here, but it is work done for an object about to be thrown
  away.
- Tuning `MaxRetain` from the mean request size. The distribution's tail is what
  fills the pool.
