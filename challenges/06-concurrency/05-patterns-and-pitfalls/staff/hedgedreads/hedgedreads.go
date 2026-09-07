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

	// CHANGE CODE BELOW THIS LINE
	answers := make(chan string)
	// CHANGE CODE ABOVE THIS LINE

	for _, replica := range replicas {
		go func(replica Replica) {
			answers <- replica(key)
		}(replica)
	}

	return <-answers, nil
}
