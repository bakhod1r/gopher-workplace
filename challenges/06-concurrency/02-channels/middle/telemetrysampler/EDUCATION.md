# Trace Span Sampler

## Intuition

Sampling is a filter whose predicate is positional rather than value-based. The channel machinery is identical to any other pipeline stage; the only thing worth getting right is that a dropped span costs nothing — no send, no buffer, no allocation.

## Approach

1. Clamp `n` to at least 1 so `%` is always defined and `n <= 0` means "keep all".
2. Make `out`, spawn a goroutine, `defer close(out)`.
3. `range` the input with a `seen` counter.
4. Send when `seen%n == 0`; increment `seen` unconditionally.

## Solution

```go
func SampleEvery(spans <-chan string, n int) <-chan string {
	if n < 1 {
		n = 1
	}

	out := make(chan string)

	go func() {
		defer close(out)

		seen := 0
		for span := range spans {
			if seen%n == 0 {
				out <- span
			}
			seen++
		}
	}()

	return out
}
```

## Walkthrough

With `n = 3` and spans s1..s6: `seen` is 0 for s1, so it is sent and the goroutine parks until the exporter takes it. s2 and s3 fail the modulo and are discarded the instant they arrive, so the producer's sends complete immediately. s4 has `seen == 3` and goes out. The input closes, `range` ends, and `close(out)` finishes the exporter's loop.

## Pitfalls

- Clamping `n` inside the goroutine but doing the modulo before the clamp — a panic on `n == 0`.
- Incrementing only on kept spans: the counter is then always a multiple of `n` and everything gets kept.
- Collecting dropped spans "just in case", which reintroduces the memory the sampler exists to save.
- Starting `seen` at 1, which keeps the `n`-th span rather than the first — a subtle off-by-one that shows up only for `n > 1`.
