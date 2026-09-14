// Package cachewarmer — Gopher Workplace challenge.
package cachewarmer

// WarmKeys pre-loads the edge cache for every key, running at most workers
// loads concurrently, and returns the loaded value per key. Duplicate keys are
// loaded once. The returned map is never nil.
//
// Examples:
//
//	keys: a,b   workers 2, load=upper => {a:A b:B}
//	keys: a,a,b workers 2, load=upper => {a:A b:B}
//	keys: (none) workers 4            => {}
func WarmKeys(keys []string, workers int, load func(key string) string) map[string]string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
