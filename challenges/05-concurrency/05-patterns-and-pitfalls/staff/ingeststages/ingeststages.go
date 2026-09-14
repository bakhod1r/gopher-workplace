// Package ingeststages — Gopher Workplace challenge.
package ingeststages

// Record is one telemetry record travelling through the ingest pipeline.
type Record struct {
	ID      int
	Payload []byte
}

// MaxStageBuffer is the deepest queue any stage of the pipeline may hold. The
// pipeline runs at line rate with millions of records an hour, so the queue
// depth — not the record count — is what fixes the steady-state memory of the
// process. A stage that sizes its queue from the workload holds the workload.
const MaxStageBuffer = 64

// StartIngest starts the enrichment stage over in and returns the stage's
// output channel, closed when in is drained.
//
// Examples:
//
//	cap(StartIngest(in, enrich)) <= MaxStageBuffer
//	StartIngest(closed empty in, enrich) => a channel that closes at once
//	every record on in comes out enriched, in order
func StartIngest(in <-chan Record, enrich func(Record) Record) <-chan Record {
	// CHANGE CODE BELOW THIS LINE
	out := make(chan Record, cap(in))
	// CHANGE CODE ABOVE THIS LINE

	go func() {
		defer close(out)
		for rec := range in {
			out <- enrich(rec)
		}
	}()

	return out
}
