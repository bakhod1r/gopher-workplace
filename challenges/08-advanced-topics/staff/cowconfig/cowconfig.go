// Package cowconfig — Gopher Workplace challenge.
package cowconfig

import (
	"maps"
	"sync/atomic"
)

var current atomic.Pointer[map[string]string]

// Set publishes cfg as the new snapshot. The caller's map is copied, so
// later writes to it are not visible to readers.
func Set(cfg map[string]string) {
	m := maps.Clone(cfg)
	if m == nil {
		m = map[string]string{}
	}
	current.Store(&m)
}

// Get reads the current config snapshot.
//
// Set publishes a new snapshot by replacing the pointer, so readers never
// lock and never observe a half-applied update.
//
// Examples:
//
//	Set(map[string]string{"a": "1"}); Get("a") => "1", true
func Get(key string) (string, bool) {
	panic("not implemented")
}
