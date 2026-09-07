// Package deadletterrouter — Gopher Workplace challenge.
package deadletterrouter

// RouteReport is the outcome of one queue drain: the jobs the handlers
// acknowledged and the ones that were routed to the dead-letter queue.
type RouteReport struct {
	Acked        []string
	DeadLettered []string
}

// RouteJobs drains the job queue with a pool of handler goroutines that fan
// their outcomes into two channels: acknowledgements on one, dead letters on
// the other. Two collectors read those channels concurrently, so a burst of
// failures can never block the handlers that are succeeding.
//
// Both report slices come back sorted, and every job appears in exactly one of
// them. A worker count below 1 means 1.
//
// Examples:
//
//	RouteJobs(["a" "poison-b"], 2, handle) => {["a"] ["poison-b"]}
//	RouteJobs(["a"], 5, handle)            => {["a"] []}
//	RouteJobs(nil, 2, handle)              => {[] []}
func RouteJobs(jobs []string, workers int, handle func(job string) error) RouteReport {
	// TODO(candidate): implement this.
	panic("not implemented")
}
