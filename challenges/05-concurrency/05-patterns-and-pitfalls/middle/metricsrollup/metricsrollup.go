// Package metricsrollup — Gopher Workplace challenge.
package metricsrollup

import "context"

// Sample is one parsed metric reading.
type Sample struct {
	Metric string
	Value  int
}

// Rollup is the aggregate the collector reports for one metric name.
type Rollup struct {
	Metric string
	Count  int
	Sum    int
}

// RollupSamples parses raw metric lines on a pool of workers and folds them
// into one rollup per metric name — a map guarded by a mutex, because unlike
// an indexed result slice the destination of each sample is not known until
// it has been parsed.
//
// The rollups come back sorted by metric name. The first parse error cancels
// the pool and is returned with a nil slice. A worker count below 1 means 1.
//
// Examples:
//
//	RollupSamples(live ctx, ["cpu:2" "cpu:3"], 2, parse) => [{cpu 2 5}]
//	RollupSamples(live ctx, ["bad-line"], 2, parse)      => errParse
//	RollupSamples(cancelled ctx, ["cpu:1"], 2, parse)    => context.Canceled
func RollupSamples(ctx context.Context, lines []string, workers int, parse func(context.Context, string) (Sample, error)) ([]Rollup, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
