# The Losers of a Hedged Read

## Intuition

A hedged read starts N goroutines and consumes one result — so N-1 sends will never be received. On an unbuffered channel each of those sends parks its goroutine permanently, holding its stack and everything the closure captured. The function returns the right answer every time, which is why the pattern reads as finished; the cost only shows up as a goroutine count that climbs with the request rate.

## Approach

1. Give the answer channel capacity `len(replicas)`.
2. Every replica can then deposit its answer without a receiver and return immediately.
3. The winner is still whichever value is first in the channel.
4. The channel and its unread answers become garbage as soon as the call returns.

## Solution

```go
// Package hedgedreads — Gopher Workplace challenge.
package hedgedreads

import "errors"

// Replica reads the key from one storage replica.
type Replica func(key string) string

// ErrNoReplicas reports a hedged read with no replicas to ask.
var ErrNoReplicas = errors.New("no replicas configured")

// HedgedRead asks every replica for the same key and returns the first answer,
// which is how the tail latency of the read path is kept off the slowest
// replica. The losers are the whole cost of the pattern: they must be able to
// finish and exit once the winner has been chosen, on a read path that runs
// thousands of times a second.
//
// Examples:
//
//	HedgedRead([fast, slow, slow], "k") => the fast replica's value, nil
//	HedgedRead(nil, "k")                => "", ErrNoReplicas
//	after N hedged reads                => no goroutines left over
func HedgedRead(replicas []Replica, key string) (string, error) {
	if len(replicas) == 0 {
		return "", ErrNoReplicas
	}

	answers := make(chan string, len(replicas))

	for _, replica := range replicas {
		go func(replica Replica) {
			answers <- replica(key)
		}(replica)
	}

	return <-answers, nil
}
```

## Walkthrough

- `three_replicas` starts three goroutines; the caller receives one answer and returns.
- With an unbuffered channel, the other two sends block forever — nothing in the function is wrong, and nothing ever finishes them.
- The load test runs 20,000 such reads and then waits, bounded, for the goroutine count to fall back: it stays around 40,000 above the baseline and the test reports the leak.
- With capacity 3, each loser deposits its value and exits, and the count settles at the baseline.

## Pitfalls

- The defect: an unbuffered answer channel strands every losing replica. Fix: buffer it to `len(replicas)`.
- Cancelling the losers instead but keeping the unbuffered channel — a replica that already computed its answer still blocks on the send.
- A `select` with `default` on the send, which silently discards an answer that might have been the winner.
- Testing the pattern once and concluding it is correct; leaks of this shape are only visible at rate.
