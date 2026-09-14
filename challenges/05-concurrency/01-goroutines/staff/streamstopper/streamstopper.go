// Package streamstopper — Gopher Workplace challenge.
package streamstopper

import (
	"sync"
	"sync/atomic"
)

// DrainStream hands records to workers goroutines until the pipeline asks to
// stop. handle returns false when the downstream sink has rejected the record
// and the whole drain must wind down; from that moment no worker may pick up
// another record.
//
// It returns how many records were handled.
//
// Examples:
//
//	DrainStream(records, 4, alwaysOK)    => len(records)
//	DrainStream(records, 4, stopsAtHalf) => about half of them
//	DrainStream(nil, 4, alwaysOK)        => 0
func DrainStream(records []string, workers int, handle func(string) bool) int {
	if len(records) == 0 || workers <= 0 {
		return 0
	}

	var stop int32
	var handled int64
	var wg sync.WaitGroup

	queue := make(chan string)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for record := range queue {
				// CHANGE CODE BELOW THIS LINE
				if stop != 0 {
					continue
				}
				atomic.AddInt64(&handled, 1)
				if !handle(record) {
					stop = 1
				}
				// CHANGE CODE ABOVE THIS LINE
			}
		}()
	}

	for _, record := range records {
		queue <- record
	}
	close(queue)

	wg.Wait()
	return int(handled)
}
