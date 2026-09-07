// Package alertsampler — Gopher Workplace challenge.
package alertsampler

// SampleAlerts pushes the alert firehose through a filter stage and a take
// stage: the filter forwards only the alerts the on-call page cares about, and
// the take stage stops the whole pipeline the moment it has collected sample
// of them.
//
// Short-circuiting matters here — the firehose is millions of alerts long, and
// a pipeline that keeps filtering after the sample is full wastes the CPU the
// paging path needs.
//
// The sampled alerts come back rendered, in stream order. A sample below 1
// takes nothing. Closing done stops every stage.
//
// Examples:
//
//	SampleAlerts(open done, ["p1-a" "info-b" "p1-c"], isPage, 2, render) => ["page:p1-a" "page:p1-c"]
//	SampleAlerts(open done, ["info-a"], isPage, 2, render)               => []
//	SampleAlerts(closed done, ["p1-a"], isPage, 2, render)               => []
func SampleAlerts(done <-chan struct{}, alerts []string, keep func(string) bool, sample int, render func(string) string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
