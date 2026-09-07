// Package cronfanout — Gopher Workplace challenge.
package cronfanout

// Job is one scheduled job and the number of times this tick must fire it.
type Job struct {
	Name string
	Runs int
}

// Result is the outcome of one job's runs on this tick.
type Result struct {
	Name   string
	OK     int
	Failed int
}

// FireJobs fires every due job concurrently — one goroutine per job, one nested
// goroutine per run — and returns one Result per job, in schedule order. A job
// with a non-positive Runs count is still reported, with both counters at zero.
//
// Examples:
//
//	FireJobs([]Job{{"rollup", 2}}, run)              => [{rollup 2 0}]
//	FireJobs([]Job{{"flaky", 2}}, run)               => [{flaky 0 2}]
//	FireJobs(nil, run)                               => []
func FireJobs(jobs []Job, run func(job string, attempt int) error) []Result {
	// TODO(candidate): implement this.
	panic("not implemented")
}
