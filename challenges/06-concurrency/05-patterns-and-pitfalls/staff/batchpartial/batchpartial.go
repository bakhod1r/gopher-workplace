// Package batchpartial — Gopher Workplace challenge.
package batchpartial

import (
	"errors"
	"sync"
)

// Outcome is what happened to one record in the batch.
type Outcome struct {
	Record int
	Err    error
}

// Write applies one record to the store.
type Write func(record int) error

// Apply writes every record in the batch concurrently and reports the outcome of
// each one.
//
// The store has no transaction across records: a record that was written stays
// written. So the caller needs to know *which* records failed, in order to retry
// exactly those — reporting the whole batch as failed makes the caller re-send
// records that are already stored, and the store is not idempotent.
//
// Examples:
//
//	records 2 and 5 fail  => those two carry errors, the rest report nil
func Apply(records []int, workers int, write Write) []Outcome {
	out := make([]Outcome, len(records))

	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, record := range records {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			out[i] = Outcome{Record: record, Err: write(record)}
		}()
	}
	wg.Wait()

	// CHANGE CODE BELOW THIS LINE
	// If anything failed, the batch failed.
	var failure error
	for _, o := range out {
		if o.Err != nil {
			failure = o.Err
			break
		}
	}
	if failure != nil {
		for i := range out {
			out[i].Err = failure
		}
	}
	// CHANGE CODE ABOVE THIS LINE

	return out
}

// unused keeps errors imported for the fix.
var _ = errors.Is
