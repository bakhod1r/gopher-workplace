// Package telemetryretry — Gopher Workplace challenge.
package telemetryretry

// FlushSinks flushes the telemetry buffer to every sink concurrently, retrying
// a failing sink inside its own goroutine up to maxAttempts times. It returns
// how many attempts each sink consumed, in input order: a sink that succeeds on
// the first try reports 1, one that never succeeds reports maxAttempts.
//
// A maxAttempts of zero or less means no flush is attempted at all.
//
// Examples:
//
//	FlushSinks([]string{"kafka", "s3"}, 3, send)  => [1 1]
//	FlushSinks([]string{"flaky"}, 3, send)        => [2]
//	FlushSinks(nil, 3, send)                      => []
func FlushSinks(sinks []string, maxAttempts int, send func(sink string, attempt int) error) []int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
