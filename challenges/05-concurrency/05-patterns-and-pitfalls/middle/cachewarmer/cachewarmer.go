// Package cachewarmer — Gopher Workplace challenge.
package cachewarmer

// WarmReport is what a warm-up run produced: the rendered cache entries, and
// how many requested keys were dropped as duplicates.
type WarmReport struct {
	Warmed     []string
	Duplicates int
}

// WarmCache pushes the requested keys through a generator stage, a dedupe
// stage, and a pool of warmer goroutines. The dedupe stage is a single
// goroutine owning a seen-set, so no lock is needed to keep a key from being
// rendered twice — a duplicate key would otherwise cost a full origin fetch.
//
// The warmed entries come back sorted. Closing done stops all three stages.
//
// Examples:
//
//	WarmCache(open done, ["a" "b" "a"], 2, warm) => {["hot:a" "hot:b"] 1}
//	WarmCache(open done, nil, 2, warm)           => {[] 0}
//	WarmCache(closed done, ["a"], 2, warm)       => {[] 0}
func WarmCache(done <-chan struct{}, keys []string, workers int, warm func(key string) string) WarmReport {
	// TODO(candidate): implement this.
	panic("not implemented")
}
