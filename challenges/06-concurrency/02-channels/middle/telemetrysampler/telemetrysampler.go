// Package telemetrysampler — Gopher Workplace challenge.
package telemetrysampler

// SampleEvery thins a telemetry stream down to one span in every n, keeping
// the first span it sees and then every n-th one after it. Dropped spans are
// discarded immediately, never buffered. An n of one or less keeps everything.
// The returned channel is closed once spans is drained.
//
// Examples:
//
//	spans: s1..s5 n 2 => s1 s3 s5
//	spans: s1..s3 n 3 => s1
//	spans: s1,s2  n 1 => s1 s2
func SampleEvery(spans <-chan string, n int) <-chan string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
