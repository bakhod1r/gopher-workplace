// Package queueclose — Gopher Workplace challenge.
package queueclose

import "sync"

// IngestBatch feeds records from workers producer goroutines into one consumer
// that offers each record to the sink. When the sink refuses a record the whole
// ingest winds down: the producers stop sending and the consumer returns what
// it managed to accept.
//
// It returns the number of records accepted and whether the sink refused one.
//
// Examples:
//
//	IngestBatch(records, 4, alwaysAccepts) => len(records), false
//	IngestBatch(records, 4, refusesAt10)   => 9, true
//	IngestBatch(nil, 4, alwaysAccepts)     => 0, false
func IngestBatch(records []string, workers int, accept func(string) bool) (int, bool) {
	if len(records) == 0 || workers <= 0 {
		return 0, false
	}

	queue := make(chan string)
	done := make(chan struct{})
	var wg sync.WaitGroup

	chunk := (len(records) + workers - 1) / workers
	for start := 0; start < len(records); start += chunk {
		end := start + chunk
		if end > len(records) {
			end = len(records)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			for _, record := range part {
				select {
				case queue <- record:
				case <-done:
					return
				}
			}
		}(records[start:end])
	}
	go func() {
		wg.Wait()
		close(queue)
	}()

	accepted := 0
	refused := false
	for record := range queue {
		if !accept(record) {
			refused = true
			// CHANGE CODE BELOW THIS LINE
			close(queue)
			// CHANGE CODE ABOVE THIS LINE
			break
		}
		accepted++
	}

	return accepted, refused
}
