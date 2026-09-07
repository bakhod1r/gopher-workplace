// Package publishbarrier — Gopher Workplace challenge.
package publishbarrier

// Snapshot is one immutable feature-flag snapshot. Generation and Flags are
// written together and must always be observed together.
type Snapshot struct {
	Generation int64
	Flags      map[string]bool
}

// Publisher hands the newest flag snapshot to every request goroutine. One
// goroutine publishes; thousands read on the request path, so readers must
// never take a lock — but they must never observe a half-published snapshot
// either.
type Publisher struct {
	// CHANGE CODE BELOW THIS LINE
	snapshot  *Snapshot
	published bool
}

// Publish installs a new snapshot. Called only by the config watcher.
func (p *Publisher) Publish(s *Snapshot) {
	p.snapshot = s
	p.published = true
}

// Current returns the newest published snapshot, or nil and false before the
// first publication.
//
// Examples:
//
//	before any Publish => nil, false
//	after Publish(s)   => s, true
func (p *Publisher) Current() (*Snapshot, bool) {
	if !p.published {
		return nil, false
	}
	return p.snapshot, true
}

// CHANGE CODE ABOVE THIS LINE
