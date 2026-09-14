// Package flushtail — Gopher Workplace challenge.
package flushtail

// Record is one buffered write-ahead record waiting to be flushed to disk.
type Record struct {
	Seq  int64
	Body string
}

// FlushAll drains every record the spooler will ever produce and returns them
// in arrival order. The producer closes spool when it has written its last
// record, so the close — not the momentary emptiness of the channel — is what
// says the stream is finished.
//
// Examples:
//
//	producer sends 3 records then closes => FlushAll returns all 3
//	producer closes immediately          => FlushAll returns an empty slice
func FlushAll(spool <-chan Record) []Record {
	out := make([]Record, 0, 64)
	// CHANGE CODE BELOW THIS LINE
	for len(spool) > 0 {
		out = append(out, <-spool)
	}
	// CHANGE CODE ABOVE THIS LINE
	return out
}
