# Billing Meter Spill

## Intuition

`select` with a `default` arm is not "a send that is more efficient". It is a send **plus an explicit decision to discard the value if the receiver is not ready right now**. The `default` arm is where that discarded sample goes: nowhere.

The reason this bug ships is that blocking *looks* like the problem. When billing falls behind, the meter blocks, the ingest pipeline slows, and every latency graph gets worse. Making the send non-blocking fixes all of those graphs instantly — because the pipeline is now throwing away the work it cannot keep up with. The system has not become faster; it has become lossy, and lost billing samples surface weeks later in a reconciliation report nobody can explain.

Blocking *is* the feature. A blocked send propagates the slowdown backwards to whoever is producing too fast, which is precisely what backpressure means. Shedding load is a legitimate strategy for sampled telemetry, where losing 1% of points changes nothing; it is never legitimate for money.

## Approach

1. Replace the whole `select`/`default` with a plain blocking send: `out <- s`.
2. When `out` is full, the meter blocks; it therefore stops receiving from `in`; `in` fills; the producer blocks in turn. The chain is the backpressure.
3. Nothing else changes — `for range in` still terminates on the producer's close, and `close(out)` still runs exactly once afterwards.

## Solution

```go
// Package meterspill — Gopher Workplace challenge.
package meterspill

// Sample is one metered usage record for a billing account.
type Sample struct {
	Account string
	Units   int64
}

// Meter forwards every usage sample from in to out and closes out when in is
// drained. Billing is the consumer: a sample that does not arrive is revenue
// that is never invoiced, so the meter must apply backpressure to the producer
// rather than shed load when the consumer falls behind.
//
// Examples:
//
//	Meter(in, out) => every sample sent to in arrives on out, in order
//	in closed empty => out is closed with nothing sent
func Meter(in <-chan Sample, out chan<- Sample) {
	for s := range in {
		out <- s
	}
	close(out)
}
```

## Walkthrough

- The units are the sample's index plus one, so the expected total is the triangular number `n(n+1)/2`. Checking the *sum* as well as the count means a drop cannot hide: losing any sample changes the total, and losing the last one changes it by the largest amount.
- `TestMeterDeliversEverySample`'s `out_smaller_than_input` row feeds 5,000 samples through a four-slot output. Under the planted code the consumer cannot possibly keep four slots free, so the `default` arm fires constantly and the count comes back a fraction of 5,000.
- `TestSlowConsumerLosesNothing` makes the consumer deliberately slower than the producer — busy yielding with `runtime.Gosched()`, never sleeping, so the test stays deterministic — and demands all 2,000 samples. This is the invariant stated directly: slow consumer, zero loss.
- `TestScaleAndGoroutineCeiling` runs 100,000 samples through a four-slot buffer while sampling `runtime.NumGoroutine()`. The ceiling rules out the other tempting "fix": spawning a goroutine per blocked send, which preserves the samples and replaces the leak of data with a leak of goroutines.
- `TestAllocationBudget` keeps the meter a true pass-through: a `Sample` forwarded by value must not be boxed, wrapped, or spilled into a slice.

## Pitfalls

- **`select { case out <- s: default: }`.** The planted defect: an explicit, silent discard.
- **Spilling to an unbounded slice** when the send would block, and draining it later. Memory now grows without limit under exactly the conditions that caused the overload — an out-of-memory kill instead of a lost sample.
- **`go func() { out <- s }()` on the `default` path.** Order is destroyed, and the goroutine count tracks the backlog; the ceiling test catches it.
- **Growing the `out` buffer** and keeping the `default`. Loss becomes rarer, and therefore much harder to detect — strictly worse than a loud failure.
- **Counting drops in a metric and calling it handled.** A counter tells you how much revenue you lost; it does not stop losing it. If shedding is genuinely intended, that is a product decision recorded in the API, not an implementation detail of a forwarding loop.
- **Adding a timeout to the send.** A slow consumer is not a stuck consumer; a timeout converts backpressure into loss with an extra step and a timer per sample.
- **Believing the block is a deadlock.** It is not: the consumer is running and will take the sample. A deadlock is nobody able to proceed; this is one party waiting for another that is actively working.
