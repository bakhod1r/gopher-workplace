# Peak Tracker

## Intuition

`if v > max.Load() { max.Store(v) }` reads, decides, and writes as three separate operations. Between the read and the write, another goroutine can install a *higher* value — and the store then overwrites it with a lower one. The invariant the whole type exists to maintain, "the maximum never decreases", is broken by its own update.

The damage is quiet and directional: peaks only ever get lost, never invented, so the number always looks plausible. The spike that justified another three machines simply never appears in the metric.

`CompareAndSwap` closes the gap by making the write conditional on the value the decision was based on. If somebody moved the maximum in the meantime, the swap fails, and the loop re-reads and re-decides — possibly concluding that no write is needed at all, because the new value is now already below the maximum.

## Approach

1. Loop: load the current maximum.
2. Return immediately if the sample does not beat it.
3. Otherwise `CompareAndSwap`; on failure, loop and re-decide.

## Solution

```go
for {
	current := p.max.Load()
	if v <= current {
		return
	}
	if p.max.CompareAndSwap(current, v) {
		return
	}
}
```

## Walkthrough

- The sequential table passes with the bug: with one goroutine there is no gap to lose a value in.
- `TestConcurrentObservationsKeepThePeak` is the discriminator — a single spike against 32 observers of ordinary traffic, repeated 500 rounds so a rare interleaving becomes a certainty. It fails within the first handful of rounds.
- `TestPeakNeverGoesDown` watches the invariant *while* samples arrive, so a fix that produces the right final answer by some other route is still checked for monotonicity.
- Under `-race` the buggy version is clean: every access is a properly typed atomic. This is a logic defect on top of race-free code, and only an invariant test finds it.

## Pitfalls

- Load–compare–Store on shared atomic state — the defect here.
- Keeping the check outside the CAS loop: the retry then commits a decision made against a value that no longer exists.
- A mutex around the whole update: correct, and it serialises a hot path that CAS handles lock-free.
- `Store` without any comparison: the "peak" becomes the most recent sample.
