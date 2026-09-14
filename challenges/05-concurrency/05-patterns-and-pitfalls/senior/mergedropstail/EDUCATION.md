# Event Feed Merge

## Intuition

A closed channel is not the end of the merge — it is the end of *one source*. The backup arm already knows this: it sets `b = nil` and carries on, which both retires the finished feed and stops the `select` from spinning on a channel that is permanently ready. The primary arm takes the same signal and returns from the whole function.

With a balanced test that difference is invisible, because both feeds close at roughly the same moment. In production the primary closes first and takes the backup's remaining five hundred events with it.

## Approach

1. Make the primary arm behave like the backup arm: on `!ok`, set `a = nil` and `continue`.
2. The loop condition `a != nil || b != nil` then ends the merge exactly when both feeds have closed.
3. Leave the sort where it is — merge order is scheduler order.

## Solution

```go
// Package mergedropstail — Gopher Workplace challenge.
package mergedropstail

import "sort"

// MergeFeeds merges the primary and backup event feeds into one stream and
// returns every rendered event, sorted.
//
// The two feeds are wildly different lengths — the primary usually goes quiet
// long before the backup does — so the merge must keep draining whichever feed
// is still producing.
//
// Examples:
//
//	MergeFeeds(["p1"], ["b1" "b2"], render) => ["e:b1" "e:b2" "e:p1"]
//	MergeFeeds(nil, ["b1"], render)         => ["e:b1"]
//	MergeFeeds(nil, nil, render)            => []
func MergeFeeds(primary, backup []string, render func(string) string) []string {
	out := []string{}
	if len(primary) == 0 && len(backup) == 0 {
		return out
	}

	feed := func(events []string) <-chan string {
		ch := make(chan string)
		go func() {
			defer close(ch)
			for _, e := range events {
				ch <- e
			}
		}()
		return ch
	}

	a, b := feed(primary), feed(backup)
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			out = append(out, render(v))
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			out = append(out, render(v))
		}
	}

	return sorted(out)
}

func sorted(s []string) []string {
	sort.Strings(s)
	return s
}
```

## Walkthrough

- `balanced` and `one_each` pass in both versions: whichever feed closes first, there is nothing meaningful left in the other.
- `primary_only` is the interesting near-miss — the primary closes, the broken version returns, and the backup was empty anyway, so it still looks right.
- `TestMergeFeedsDrainsTheLongFeed` is the production shape: two primary events against five hundred backup events. The broken merge returns a handful and the count assertion names the cause.
- With the fix, `a = nil` removes the primary from the `select`, the loop keeps taking the backup arm until it closes too, and the condition finally goes false.

## Pitfalls

- `break` instead of `continue`: `break` inside a `select` leaves the `select`, not the loop — here it happens to be equivalent, which is exactly why it is a confusing habit.
- Leaving the closed channel in the `select` without nil-ing it: the loop busy-spins on the always-ready arm and burns a core.
- Tracking "how many feeds are done" with a counter instead of nil-ing: it works, but the closed arm still competes in every `select`.
- Testing with two equal-length feeds: guarantees the bug ships.
