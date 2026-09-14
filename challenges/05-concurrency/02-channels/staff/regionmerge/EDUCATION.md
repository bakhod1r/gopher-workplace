# Regional Feed Merge

## Intuition

Two facts about closed channels, which together explain the whole bug:

1. A closed channel is **permanently ready** to receive. Its `select` case never blocks again, so once the standby feed closes, that case competes with the primary's on equal terms, forever.
2. Receiving from it yields the **zero value** with `ok == false`. There is no error, no panic — just a `Reading{}` that looks like data.

So a merge has to *retire* a case, not just recognise it. The idiom is to assign `nil` to the local channel variable: a receive on a nil channel blocks forever, which removes that case from the `select` entirely without any extra state. The loop then runs until every input has been retired.

The planted code recognises the close correctly — and then closes `out` and returns, throwing away everything the other feed had not yet sent. That is the specific failure the two-value receive is *supposed* to prevent, moved one step later.

## Approach

1. Loop while at least one input is still live: `for primary != nil || standby != nil`.
2. In each case, use `v, ok := <-ch`. On `!ok`, set that variable to `nil` and `continue` — do not forward the zero value, and do not return.
3. Otherwise forward the reading.
4. `close(out)` once, after the loop, when both are nil.

## Solution

```go
// Package regionmerge — Gopher Workplace challenge.
package regionmerge

// Reading is one metric sample from a regional collector.
type Reading struct {
	Region string
	Value  int64
}

// MergeRegions interleaves two regional feeds into out and closes it once both
// feeds have been fully drained. Each feed is closed by its producer when it
// has no more readings. A feed that has closed contributes nothing more, and
// the merge must keep serving the other feed until it too is done — every
// reading a producer sent has to reach out.
//
// Examples:
//
//	primary sends 2, standby sends 3 => out receives exactly those 5 readings
//	both feeds closed immediately     => out is closed with nothing sent
func MergeRegions(primary, standby <-chan Reading, out chan<- Reading) {
	for primary != nil || standby != nil {
		select {
		case r, ok := <-primary:
			if !ok {
				primary = nil
				continue
			}
			out <- r
		case r, ok := <-standby:
			if !ok {
				standby = nil
				continue
			}
			out <- r
		}
	}
	close(out)
}
```

## Walkthrough

- `TestNoPhantomReadings` is the decisive one: the standby feed carries a single reading and then closes, while the primary still has 2,000 queued. Under the planted code, the moment the standby's closed case is selected — which happens within the first handful of iterations, since a closed case is always ready — `out` is closed and the remaining primary readings are gone. The count comes back far short of 2,000.
- `TestMergeRegions`'s `primary_only` and `standby_only` rows make the same point at small scale, with one feed closed before the merge even starts.
- `TestValuesSurviveTheMerge` checks payloads rather than counts: each region must deliver a full set of distinct values, so neither a dropped tail nor a forwarded zero value can pass.
- `TestScaleAndGoroutineCeiling` merges 100,000 readings while sampling `runtime.NumGoroutine()`. A merge is one goroutine and two inputs; the ceiling rules out "solving" termination by spawning a drainer per feed.
- `TestAllocationBudget` pins the steady state: forwarding a `Reading` by value must not allocate, so no per-message boxing, wrapping, or slice building.

## Pitfalls

- **`close(out); return` on the first `!ok`.** The planted bug — correct detection, wrong response, and the other feed's tail is silently lost.
- **Leaving the closed case in the `select` and just skipping it.** The loop then spins hot on a permanently-ready case, burning a core while the live feed starves; and without a nil-out the termination condition never becomes false.
- **Ignoring `ok` and forwarding whatever arrives.** Downstream receives an endless stream of `Reading{}` — the "silent" version of the same defect, where dashboards read zero instead of missing.
- **Using a sentinel value (`r.Region == ""`) to detect closure.** It works only until a producer legitimately sends that value, and it conflates data with control.
- **Counting expected messages and stopping at N.** The merge does not know N; the producers' `close` is the protocol.
- **Closing `out` in both branches** and reaching `close` twice — that panics.
- **Draining the retired feed "to be safe" before returning.** A closed, empty channel has nothing to drain; the cost is real only in the confusion it causes.
