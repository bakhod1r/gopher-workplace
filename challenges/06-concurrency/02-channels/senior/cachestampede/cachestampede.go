// Package cachestampede — Gopher Workplace challenge.
package cachestampede

// Entry is one warmed cache entry.
type Entry struct {
	Key   string
	Value string
}

// WarmKeys loads every key once and streams the warmed entries to the caller,
// which ranges over the returned channel. The channel is closed when the warm
// pass is over — including a pass with nothing to warm.
//
// Examples:
//
//	keys a,b load=upper => {a A} {b B}, then closed
//	keys a   load=upper => {a A},       then closed
//	keys (none)         => closed immediately
func WarmKeys(keys []string, load func(key string) string) <-chan Entry {
	out := make(chan Entry)

	go func() {
		if len(keys) == 0 {
			// CHANGE CODE BELOW THIS LINE
			return
			// CHANGE CODE ABOVE THIS LINE
		}
		defer close(out)

		seen := make(map[string]bool, len(keys))
		for _, key := range keys {
			if seen[key] {
				continue
			}
			seen[key] = true
			out <- Entry{Key: key, Value: load(key)}
		}
	}()

	return out
}
