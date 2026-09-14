# Suggestion Take Stage

## Intuition

The upstream stages were built to be interruptible: each of their sends is a `select` against `stop`. That machinery is inert unless somebody actually closes `stop` — and nobody does. So when the take stage breaks out of its loop with a full sample, the filter is left parked on `matched <- s` and the generator on `raw <- s`, forever.

Nothing about the *result* is wrong, which is why this class of defect reaches production: it is visible only as a slow, steady climb in goroutine count and memory on a service that handles thousands of autocomplete requests a second.

## Approach

1. `defer close(stop)` at the top of the take stage, before the collection loop.
2. `defer`, not a plain `close` after the loop: the loop has three exits — the sample filling, the feed running out, and any future early return — and all of them must signal.
3. Nothing else changes: the two stages already have the `select` arms that make the signal effective.

## Solution

```go
// Package suggesttake — Gopher Workplace challenge.
package suggesttake

// TakeSuggestions streams the raw suggestion feed through a filter stage and a
// take stage: the filter forwards only suggestions the ranker accepts, and the
// take stage collects the first sample of them and shuts the pipeline down.
//
// The feed is effectively unbounded in production, so the upstream stages must
// stop as soon as the sample is full.
//
// Examples:
//
//	TakeSuggestions(["go-a" "x" "go-b"], keep, 2, render) => ["s:go-a" "s:go-b"]
//	TakeSuggestions(["x"], keep, 2, render)               => []
//	TakeSuggestions(nil, keep, 2, render)                 => []
func TakeSuggestions(feed []string, keep func(string) bool, sample int, render func(string) string) []string {
	out := []string{}
	if len(feed) == 0 || sample < 1 {
		return out
	}

	stop := make(chan struct{})

	raw := make(chan string)
	go func() {
		defer close(raw)
		for _, s := range feed {
			select {
			case <-stop:
				return
			case raw <- s:
			}
		}
	}()

	matched := make(chan string)
	go func() {
		defer close(matched)
		for s := range raw {
			if !keep(s) {
				continue
			}
			select {
			case <-stop:
				return
			case matched <- s:
			}
		}
	}()

	defer close(stop)
	for s := range matched {
		out = append(out, render(s))
		if len(out) == sample {
			break
		}
	}

	return out
}
```

## Walkthrough

- Every table case passes in both versions: the sample is right, the order is right, the empty cases are right. Correctness tests cannot see this bug.
- `TestTakeSuggestionsStopsTheUpstream` feeds 5 000 matching suggestions and takes 5. The broken version returns the right five and leaves the filter blocked on suggestion six and the generator blocked on seven; the goroutine count never returns to baseline and the bounded check reports it after three seconds instead of hanging the run.
- With `defer close(stop)`, both stages take their `stop` arm, run their own `defer close(...)`, and are gone before the function returns.
- `no_matches` is worth tracing: the filter drains the whole feed, forwards nothing, closes `matched`, and the collector's `range` ends naturally. The close still fires — harmlessly — because it is a `defer`.

## Pitfalls

- `close(stop)` placed after the loop instead of in a `defer`: the `no_matches` path still reaches it, but any future `return` inside the loop silently re-introduces the leak.
- Closing `matched` from the take stage to unblock the filter: the filter then panics sending on a closed channel.
- Draining the rest of `matched` instead of signalling: correct, but it walks the entire unbounded feed — the exact cost the take stage exists to avoid.
- Buffering the stage channels: the leak becomes intermittent, which is worse than reproducible.
