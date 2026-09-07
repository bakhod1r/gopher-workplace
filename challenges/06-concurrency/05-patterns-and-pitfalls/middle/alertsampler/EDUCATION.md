# On-Call Alert Sampler

## Intuition

Cancellation in a pipeline travels the opposite way to data. Values flow generator → filter → take; the *decision to stop* flows take → filter → generator. Both `done` and the take stage's own `stop` channel are the wires for that reverse signal, and closing a channel is the broadcast primitive that reaches every stage at once.

## Approach

1. Return an empty slice when there is nothing to sample or `sample < 1`.
2. Create `stop := make(chan struct{})` and `defer close(stop)` in the collector — leaving the function is what tears the pipeline down.
3. Generator goroutine: send each alert, `select`ing on `done` and `stop`; `defer close(alertsCh)`.
4. Filter goroutine: range the generator's channel, forward only where `keep` is true, again `select`ing on `done` and `stop`; `defer close(matched)`.
5. Collector on the caller's goroutine: range `matched`, appending `render(a)`, and `break` once `len(out) == sample`.

## Solution

```go
func SampleAlerts(done <-chan struct{}, alerts []string, keep func(string) bool, sample int, render func(string) string) []string {
	out := []string{}
	if len(alerts) == 0 || sample < 1 {
		return out
	}

	stop := make(chan struct{})
	defer close(stop)

	raw := make(chan string)
	go func() {
		defer close(raw)
		for _, a := range alerts {
			select {
			case <-done:
				return
			case <-stop:
				return
			case raw <- a:
			}
		}
	}()

	matched := make(chan string)
	go func() {
		defer close(matched)
		for a := range raw {
			if !keep(a) {
				continue
			}
			select {
			case <-done:
				return
			case <-stop:
				return
			case matched <- a:
			}
		}
	}()

	for a := range matched {
		out = append(out, render(a))
		if len(out) == sample {
			break
		}
	}
	return out
}
```

## Walkthrough

With 20 000 pageable alerts and a sample of 5, the collector takes five values and breaks. The deferred `close(stop)` then fires: the filter is parked on its `select` trying to hand over alert 6 or 7, sees `stop`, and returns; the generator does the same. Only a couple of alerts beyond the sample are ever inspected — a constant overrun set by the number of unbuffered hops, which is why the test can assert fewer than forty `keep` calls out of twenty thousand.

The noise test is the mirror image: 5 000 non-matching alerts are filtered away and never reach the collector, and the two real pages at the end still arrive in order.

## Pitfalls

- Collecting `sample` values and simply returning without closing anything: both upstream goroutines stay blocked on their sends forever — a textbook goroutine leak.
- `close(stop)` at the point of the `break` rather than in a `defer`: an early return path (empty stream, `done` closed) then leaks instead.
- Filtering in the collector instead of a stage: correct output, but every alert crosses a channel, and the short-circuit saves far less.
- Buffering the stage channels "for speed": the generator races ahead and inspects thousands of alerts that the sample never needs.
