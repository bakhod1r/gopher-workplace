// Package auditdrain — Gopher Workplace challenge.
package auditdrain

// DrainAuditLog collects audit events until the stream ends or the service is
// asked to shut down. Closing stop means "stop accepting new work", not "throw
// work away": the events already queued in the channel are still collected,
// and only an empty queue ends the drain.
//
// Examples:
//
//	events: a,b,c (closed) stop open        => [a b c]
//	events: a,b (buffered) stop closed      => [a b]
//	events: (empty, open)  stop closed      => nil
func DrainAuditLog(events <-chan string, stop <-chan struct{}) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
