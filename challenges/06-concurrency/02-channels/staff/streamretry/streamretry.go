// Package streamretry — Gopher Workplace challenge.
package streamretry

import "errors"

// Chunk is one block of a streamed export.
type Chunk struct {
	Offset int
	Bytes  int
}

// ErrExhausted is returned when every attempt failed.
var ErrExhausted = errors.New("streamretry: all attempts failed")

// Stream runs produce until it succeeds or attempts are exhausted, forwarding
// every chunk it emits to out. A failed attempt is retried from the beginning,
// so the consumer may see chunks from more than one attempt. out is closed
// exactly once, when Stream is finished with it — whether it succeeded or not.
//
// Examples:
//
//	produce succeeds first time  => its chunks, then out closes, nil error
//	produce fails then succeeds  => both attempts' chunks, then out closes
//	every attempt fails          => out closes and ErrExhausted is returned
func Stream(attempts int, produce func(attempt int, out chan<- Chunk) error, out chan<- Chunk) error {
	if attempts < 1 {
		attempts = 1
	}

	// CHANGE CODE BELOW THIS LINE
	for a := 1; a <= attempts; a++ {
		err := produce(a, out)
		close(out)
		if err == nil {
			return nil
		}
	}
	return ErrExhausted
	// CHANGE CODE ABOVE THIS LINE
}
