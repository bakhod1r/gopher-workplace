# Snapshot Publish

## Intuition

The mutex here protects the *field*, not the *map*. `Snapshot` takes the read lock, copies the map header out, and releases — and from that moment the caller is walking a map that this type no longer has any lock over. When `Apply` then writes into that same map, the write and the reader's iteration are concurrent, whatever locks `Apply` holds.

That is why the crash message says *iteration*: the runtime notices a map being written while somebody is ranging over it and calls `fatal error`, which does not unwind and cannot be recovered.

The pattern that makes handing out a reference safe is copy-on-write: a published value is immutable, and a new revision is a brand-new value swapped into the field. Readers holding revision 7 keep a stable, self-consistent revision 7 for as long as they like, and the memory is reclaimed when the last of them lets go.

## Approach

1. Under the write lock, allocate a new map sized for the current revision plus the updates.
2. Copy every existing entry into it, then apply the updates on top.
3. Assign it to `s.current`. The previous map is now immutable and owned by whoever is still reading it.

## Solution

```go
// Package snapshotpublish — Gopher Workplace challenge.
package snapshotpublish

import "sync"

// Settings holds the feature flags every request handler reads. Handlers take a
// snapshot and then read from it for the whole request, so a snapshot must be a
// stable view: whatever the reload goroutine does afterwards, the map a handler
// is holding must not change under it.
//
// The zero value is not usable; call NewSettings.
type Settings struct {
	mu      sync.RWMutex
	current map[string]string
}

// NewSettings returns settings seeded with the given flags.
func NewSettings(initial map[string]string) *Settings {
	current := make(map[string]string, len(initial))
	for k, v := range initial {
		current[k] = v
	}
	return &Settings{current: current}
}

// Snapshot returns the flag set a handler should serve one request with.
func (s *Settings) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// Apply publishes a new revision of the flags.
//
// Examples:
//
//	s.Apply(map[string]string{"beta": "on"}); s.Snapshot()["beta"] => "on"
//	s.Apply(nil)                                                   => flags unchanged
//	handler holding an older snapshot                              => still sees its own revision
func (s *Settings) Apply(updates map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make(map[string]string, len(s.current)+len(updates))
	for key, value := range s.current {
		next[key] = value
	}
	for key, value := range updates {
		next[key] = value
	}
	s.current = next
}
```

## Walkthrough

- Every sequential table case passes with the bug in place. Mutating the map under the write lock is correct as long as nobody is holding a reference to it, and in a single-goroutine test nobody ever is.
- `TestSnapshotIsStable` runs 32 readers taking 64,000 snapshots between them while a reload loop publishes 500 revisions. Under `-race` the detector reports the write in `Apply` against a reader's iteration; without it the process may hit the runtime's fatal concurrent-map check.
- The readers also count the entries in their snapshot, so a partially applied revision is caught as a size change even on a lucky run.
- After the fix the reload builds a whole new map and swaps the field. A reader that took revision 7 keeps iterating revision 7 while revision 8 is being built next to it. Nothing is ever written to a published map.
- The cost is one allocation and a copy per reload — trivially cheap here, and the reason this pattern suits read-mostly configuration: readers pay nothing at all.

## Pitfalls

- Making `Snapshot` return a defensive copy instead. It is correct, and it moves the cost from the rare write to the hot read — the wrong trade for read-mostly data.
- Keeping the in-place mutation and telling callers "don't hold the map". That is an invariant no compiler checks and every new handler breaks.
- Swapping the field without the lock. The map contents are then fine, but the field write races with `Snapshot`'s read — use the lock, or `atomic.Pointer[map[string]string]` if you want it lock-free.
- Reusing the previous map when `updates` is empty and calling it an optimisation. It is, and the moment someone adds a fast path that mutates it, the bug is back.
- Assuming `sync.Map` would fix this. It makes individual operations safe; it does not give a reader a consistent multi-key view.
