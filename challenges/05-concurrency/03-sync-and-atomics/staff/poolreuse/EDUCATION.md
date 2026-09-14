# Pool Reuse

## Intuition

`sync.Pool.Put` is a transfer of ownership. Once a buffer is in the pool, the very next `Get` — possibly on another goroutine, possibly a microsecond later — may take it and start writing. Returning a slice that points into that same array means the caller is reading memory somebody else now owns.

The result is corruption at a distance. Nothing goes wrong at the `Put`; the wrong bytes surface later, in a different request's response, and the stack trace points at the socket write rather than at this line. Under concurrency it is one customer's rows inside another customer's payload.

The type already has the right shape: `Release` is where the buffer goes back, called by the caller when it has finished with the bytes. `Render` simply must not do it too.

## Approach

1. Do not `Put` in `Render`.
2. Return the buffer and let the caller `Release` it when it is done.

## Solution

```go
// The buffer belongs to the caller until it calls Release.
return buf
```

## Walkthrough

- `TestRenderProducesTheWireFormat` passes with the bug: the bytes are read immediately, before anything can reuse them.
- `TestRenderedBytesSurviveTheNextRender` is the discriminator and needs no concurrency at all — the second `Render` takes the same buffer straight back out of the pool.
- `TestConcurrentRendersDoNotShareMemory` is the production shape: 32 workers, each asserting its own rows survived, which is the cross-request leak stated as a test.
- `TestBuffersAreActuallyReused` keeps the pooling worthwhile, so a "fix" that stops using the pool (or allocates a fresh slice per call) also fails.
- `Release` reslices to zero length before putting the buffer back, so the next caller starts clean — the companion mistake to this one is skipping that reset.

## Pitfalls

- `Put` before the value's last reader is done — the defect here.
- Returning `string(buf)` to make it safe: correct, and it copies on every render, which is the cost the pool exists to avoid.
- Keeping a reference after calling `Release`: the mirror-image error, and the tests' `Release`-then-stop discipline is what avoids it.
- Putting a buffer back twice: two callers then own the same array with no warning at all.
