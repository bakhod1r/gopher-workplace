// Package deferinloopbug — Gopher Workplace challenge.
package deferinloopbug

import "errors"

// Resource is a handle that must be released before the next one is taken —
// a file descriptor, a pooled connection, a held lock.
type Resource struct {
	tracker *Tracker
	closed  bool
}

// Close releases the resource. Closing twice is an error.
func (r *Resource) Close() error {
	if r.closed {
		return errors.New("already closed")
	}
	r.closed = true
	r.tracker.open--
	return nil
}

// Tracker records how many resources are open at once.
type Tracker struct {
	open int
	peak int
}

// Open takes a resource and records the new high-water mark.
//
// Examples:
//
//	(&Tracker{}).Open().Close() => nil
func (t *Tracker) Open() *Resource {
	t.open++
	if t.open > t.peak {
		t.peak = t.open
	}
	return &Resource{tracker: t}
}

// Peak reports the largest number of resources open simultaneously.
func (t *Tracker) Peak() int { return t.peak }

// OpenCount reports how many resources are open right now.
func (t *Tracker) OpenCount() int { return t.open }

// ProcessAll handles n items, taking one resource per item. Only one resource
// may be open at a time: each is released before the next is taken.
//
// Examples:
//
//	t := &Tracker{}; ProcessAll(t, 100); t.Peak() => 1
func ProcessAll(t *Tracker, n int) int {
	done := 0
	for i := 0; i < n; i++ {
		r := t.Open()
		done++
		// CHANGE CODE BELOW THIS LINE
		defer r.Close()
		// CHANGE CODE ABOVE THIS LINE
	}
	return done
}
