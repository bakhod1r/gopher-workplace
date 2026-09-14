// Package auditbatchflush — Gopher Workplace challenge.
package auditbatchflush

import "sync"

// ShipAuditEvents groups audit events into batches of at most size and ships
// them with a pool of workers, returning one receipt per batch in batch order.
//
// The compliance sink bills per request, so events are batched — and an audit
// log that quietly loses its tail is worse than no audit log at all.
//
// Examples:
//
//	ShipAuditEvents(["a" "b" "c"], 2, 2, ship) => ["0:a+b" "1:c"]
//	ShipAuditEvents(["a"], 5, 2, ship)         => ["0:a"]
//	ShipAuditEvents(nil, 2, 2, ship)           => []
func ShipAuditEvents(events []string, size, workers int, ship func(seq int, batch []string) string) []string {
	if len(events) == 0 {
		return []string{}
	}
	if size < 1 {
		size = 1
	}
	if workers < 1 {
		workers = 1
	}

	nBatches := (len(events) + size - 1) / size
	out := make([]string, nBatches)

	type batch struct {
		seq    int
		events []string
	}
	batches := make(chan batch)

	go func() {
		defer close(batches)

		seq := 0
		buf := make([]string, 0, size)
		// CHANGE CODE BELOW THIS LINE
		for _, e := range events {
			buf = append(buf, e)
			if len(buf) < size {
				continue
			}
			batches <- batch{seq: seq, events: buf}
			seq++
			buf = make([]string, 0, size)
		}
		// CHANGE CODE ABOVE THIS LINE
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range batches {
				out[b.seq] = ship(b.seq, b.events)
			}
		}()
	}
	wg.Wait()

	return out
}
