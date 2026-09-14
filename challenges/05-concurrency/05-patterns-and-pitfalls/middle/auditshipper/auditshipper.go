// Package auditshipper — Gopher Workplace challenge.
package auditshipper

// AuditBatch is one group of audit events on its way to the compliance sink.
// Seq is the batch's position in the stream, counted from zero.
type AuditBatch struct {
	Seq    int
	Events []string
}

// ShipAuditLog streams audit events through a batching stage into a pool of
// shipper goroutines. The batching stage fills a buffer to size and flushes
// it; whatever is left over at the end of the stream is flushed as a final,
// short batch — the mistake that silently drops the tail of every log.
//
// Receipts come back ordered by batch sequence, because each shipper writes
// the slot its batch owns. Closing done stops the stream and the pool.
//
// Examples:
//
//	ShipAuditLog(open done, ["a" "b" "c"], 2, 2, ship) => ["0:a+b" "1:c"]
//	ShipAuditLog(open done, ["a"], 5, 2, ship)         => ["0:a"]
//	ShipAuditLog(closed done, ["a" "b"], 2, 2, ship)   => []
func ShipAuditLog(done <-chan struct{}, events []string, size, workers int, ship func(AuditBatch) string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
