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

	// CHANGE CODE BELOW THIS LINE
	abort <- struct{}{}
	// CHANGE CODE ABOVE THIS LINE

	return a, ok
}
