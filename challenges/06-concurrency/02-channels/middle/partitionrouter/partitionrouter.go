// Package partitionrouter — Gopher Workplace challenge.
package partitionrouter

// Event is one order event tagged with the region that produced it.
type Event struct {
	ID     string
	Region string
}

// RouteByRegion splits one event stream into a per-region stream, keyed by
// region name. An event whose region has no channel is dropped. Every returned
// channel is closed once events is drained, so each regional consumer can
// simply range over its own. Region order within a stream is preserved.
//
// Examples:
//
//	events: (e1,eu),(e2,us),(e3,eu) regions eu,us => eu: e1 e3 | us: e2
//	events: (e1,ap)                 regions eu    => eu: (nothing)
//	events: (none)                  regions eu    => eu: (nothing)
func RouteByRegion(events <-chan Event, regions []string) map[string]<-chan Event {
	// TODO(candidate): implement this.
	panic("not implemented")
}
