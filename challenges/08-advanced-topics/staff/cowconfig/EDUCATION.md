# Swap The Whole Config At Once

## Intuition

The map never changes after publication, so readers need no protection at all. The only shared mutable thing left is one pointer, and an atomic handles that in a single instruction.

## Approach

1. `current.Load()`; return `"", false` when it is nil.
2. Dereference and do the map lookup with the comma-ok form.
3. Return both results.

## Solution

```go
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
// 	Set(map[string]string{"a": "1"}); Get("a") => "1", true
func Get(key string) (string, bool) {
	p := current.Load()
	if p == nil {
		return "", false
	}
	v, ok := (*p)[key]
	return v, ok
}
```

## Walkthrough

A reader that loaded the old pointer just before a `Set` keeps reading the old map — a consistent older snapshot, which is what the design promises instead of a torn mixture.

## Pitfalls

- Storing the map value instead of a pointer to it; `atomic.Pointer` needs a pointer.
- Mutating a published map in place, which races with every reader.
- Forgetting the nil check and dereferencing before the first Set.
