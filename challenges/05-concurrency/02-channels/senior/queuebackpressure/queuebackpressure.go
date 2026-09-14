// Package queuebackpressure — Gopher Workplace challenge.
package queuebackpressure

// AdmitDocuments offers a burst of documents to the ingest queue without ever
// waiting. The queue holds capacity documents; anything that does not fit is
// shed so the upstream connector learns immediately that the pipeline is
// saturated. A capacity of zero or less means one slot. Both result slices
// keep the input order.
//
// Examples:
//
//	docs d1,d2,d3 capacity 2 => queued [d1 d2], shed [d3]
//	docs d1       capacity 5 => queued [d1],    shed nil
//	docs (none)   capacity 2 => queued nil,     shed nil
func AdmitDocuments(docs []string, capacity int) (queued, shed []string) {
	if capacity < 1 {
		capacity = 1
	}

	// CHANGE CODE BELOW THIS LINE
	queue := make(chan string, len(docs))
	// CHANGE CODE ABOVE THIS LINE

	for _, doc := range docs {
		select {
		case queue <- doc:
			queued = append(queued, doc)
		default:
			shed = append(shed, doc)
		}
	}

	return queued, shed
}
