// Package featuregate — Gopher Workplace challenge.
package featuregate

import "sync"

// Gate answers "is this feature on?" for every request. Resolving the answer
// means asking the flag service, which is expensive, so it happens once per
// process and the answer is cached for the lifetime of the gate.
type Gate struct {
	resolve sync.Once
	enabled bool
}

// Enabled reports whether the feature is on, resolving it with resolve on the
// first call only. Later calls reuse the cached answer, so resolve is never
// called twice however many goroutines ask at once.
//
// Examples:
//
//	first call  => resolve() result, resolve called once
//	later calls => the same answer, resolve not called again
func (g *Gate) Enabled(resolve func() bool) bool {
	// CHANGE CODE BELOW THIS LINE
	var once sync.Once
	once.Do(func() {
		g.enabled = resolve()
	})
	// CHANGE CODE ABOVE THIS LINE

	return g.enabled
}
