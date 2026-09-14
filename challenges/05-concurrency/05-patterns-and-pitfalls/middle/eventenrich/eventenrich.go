// Package eventenrich — Gopher Workplace challenge.
package eventenrich

import "context"

// EnrichStream enriches a clickstream in parallel but delivers downstream in
// strict stream order: enrich runs on a pool of workers, while deliver is
// called exactly once per event, from a single goroutine, in the order the
// events arrived.
//
// That needs a re-sequencing buffer — the pool finishes out of order, and the
// collector holds early arrivals until the event they are waiting behind shows
// up.
//
// The delivered records are returned in stream order. The first enrichment
// error cancels the pool and is returned with a nil slice.
//
// Examples:
//
//	EnrichStream(live ctx, ["a" "b"], 4, enrich, deliver) => ["out:a+geo" "out:b+geo"]
//	EnrichStream(live ctx, ["bad-a"], 4, enrich, deliver) => errEnrich
//	EnrichStream(cancelled ctx, ["a"], 4, enrich, deliver) => context.Canceled
func EnrichStream(ctx context.Context, events []string, workers int, enrich func(context.Context, string) (string, error), deliver func(string) string) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
