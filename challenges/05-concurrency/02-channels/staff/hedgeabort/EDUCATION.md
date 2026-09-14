# Hedged Query Abort

## Intuition

Channels give you two fundamentally different signalling shapes, and confusing them is the whole bug.

A **send** is a hand-off to exactly one receiver. It is a queue operation: one value, one taker. If eight goroutines are waiting on `<-abort` and you send one value, precisely one of them wakes up. The other seven are still parked, and nothing will ever wake them, because the winner has already returned and no further sends are coming.

A **close** is a state change on the channel itself. Every receive on a closed channel returns immediately — the ones already parked and every one attempted afterwards, forever. That is the only genuine one-to-many primitive channels have, and it is why `chan struct{}` closed as a signal is the canonical Go cancellation idiom (and precisely what `context.Context` does internally with its `Done()` channel).

Cancellation is inherently one-to-many. So cancellation is `close`.

## Approach

1. Leave the fan-out and the buffered `answers` channel alone: the buffer is what lets a slow winner's answer land even if nobody is receiving any more.
2. Replace the single send with `close(abort)`.
3. Every loser blocked in `<-abort` returns at once; losers that have not looked yet find the channel already closed and return immediately too.
4. It is also correct when there are no losers: closing a channel nobody is watching is a no-op, whereas a send would have to find a receiver.

## Solution

```go
// Package hedgeabort — Gopher Workplace challenge.
package hedgeabort

// Answer is one replica's response to a hedged read.
type Answer struct {
	Replica string
	Value   string
}

// Query asks every replica the same question at once and returns the first
// answer to arrive. The losing replicas must be told to stop: each one is given
// the abort channel and is expected to notice it and exit. When Query returns,
// no goroutine it started may still be running.
//
// Examples:
//
//	Query([]string{"eu", "us"}, ask) => the first answer to arrive
//	Query(nil, ask)                  => Answer{}, false
func Query(replicas []string, ask func(replica string, abort <-chan struct{}) (string, bool)) (Answer, bool) {
	if len(replicas) == 0 {
		return Answer{}, false
	}

	answers := make(chan Answer, len(replicas))
	abort := make(chan struct{}, 1)

	for _, r := range replicas {
		go func(r string) {
			value, ok := ask(r, abort)
			if !ok {
				return
			}
			answers <- Answer{Replica: r, Value: value}
		}(r)
	}

	a, ok := <-answers

	close(abort)

	return a, ok
}
```

## Walkthrough

- `TestEveryLoserIsAborted` counts abort observations at a fan-out of 64. The planted send wakes exactly one loser, so the counter reads 1 instead of 63, and `waitGoroutines` reports the 62 goroutines still parked. Both failures are deterministic — no race is involved, only arithmetic.
- The `single_replica` row exercises the no-loser case. This is why the abort channel carries a buffer slot: a send with nobody listening would otherwise block `Query` forever. `close` needs no such accommodation, which is a hint in itself that close is the right primitive here.
- `TestRepeatedQueriesDoNotLeak` is the resource ceiling: a thousand hedged queries at a fan-out of 8. It checks `runtime.NumGoroutine()` every round rather than only at the end, so it reports the leak at the round it appears rather than as one enormous final number. Under the planted code the count climbs by seven per round.
- `TestSlowLosersStillAbort` has losers do real work (busy `runtime.Gosched()`, never a sleep) before they check the abort. A closed channel stays closed, so a late-arriving loser still sees the signal — while a send that already found its one receiver is long gone.

## Pitfalls

- **`abort <- struct{}{}`.** The planted defect. It looks like a signal and is a hand-off; it wakes exactly one waiter.
- **Sending `len(replicas)-1` values in a loop.** It works only if every loser is still waiting; a loser that already returned consumes nothing, and the extra sends block the winner. Fragile arithmetic where a state change is called for.
- **Closing `abort` twice**, or closing it in each goroutine — the second close panics. Exactly one goroutine owns the close.
- **Closing `answers` instead.** The losers watch `abort`; closing the answer channel would also race with a slow winner still sending into it.
- **Dropping the buffer on `answers`.** Then a loser that answers after `Query` has returned blocks forever on its send — the same leak arriving by a different route.
- **Relying on the losers to notice by themselves** (polling with `len`, or checking a shared `bool`). A plain `bool` read from several goroutines is a data race, and polling burns the core the hedge was supposed to save.
- **Assuming the leak is harmless because the goroutines are "idle".** Each parked goroutine holds at least its stack plus the whole captured request; at a few thousand hedges a second this is an out-of-memory kill within the hour.
