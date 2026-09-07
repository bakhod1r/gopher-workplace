// Package telemetrybatch — Gopher Workplace challenge.
package telemetrybatch

// ShipSpans batches spans for the collector, shipping a batch as soon as it
// holds size spans. When the tracer's span stream ends, the partial batch that
// is still in memory must be shipped too — those are the spans of the request
// that was in flight when the process began shutting down. A size of zero or
// less means one span per batch.
//
// Examples:
//
//	spans s1,s2,s3 size 2 => [[s1 s2] [s3]]
//	spans s1,s2    size 2 => [[s1 s2]]
//	spans (none)   size 2 => nil
func ShipSpans(spans <-chan string, size int) [][]string {
	if size < 1 {
		size = 1
	}

	var (
		shipped [][]string
		batch   []string
	)

	for span := range spans {
		batch = append(batch, span)
		if len(batch) == size {
			shipped = append(shipped, batch)
			batch = nil
		}
	}

	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE

	return shipped
}
