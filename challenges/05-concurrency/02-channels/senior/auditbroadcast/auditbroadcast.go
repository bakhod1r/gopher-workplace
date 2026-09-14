// Package auditbroadcast — Gopher Workplace challenge.
package auditbroadcast

// EndOfStream is the sentinel the audit collector appends to a page of records
// to mark the end of a shipment.
const EndOfStream = "<eos>"

// ShipRecords writes each audit record to the sink and stops at the first
// EndOfStream sentinel: records after it belong to the next shipment and are
// not ours to send. The sink is closed exactly once, when shipping ends.
//
// Examples:
//
//	records r1,r2         => sink: r1 r2, closed
//	records r1,<eos>,r2   => sink: r1, closed
//	records <eos>         => sink: closed, empty
func ShipRecords(records []string, sink chan string) {
	for _, record := range records {
		if record == EndOfStream {
			// CHANGE CODE BELOW THIS LINE
			close(sink)
			continue
			// CHANGE CODE ABOVE THIS LINE
		}
		sink <- record
	}

	close(sink)
}
