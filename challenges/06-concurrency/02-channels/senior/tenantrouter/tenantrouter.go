// Package tenantrouter — Gopher Workplace challenge.
package tenantrouter

// Event is one tenant event on the shared bus.
type Event struct {
	Tenant  string
	Payload string
	Final   bool // the tenant's subscription ends with this event
}

// RouteEvents delivers each event to its tenant's channel. A Final event ends
// that tenant's subscription: its channel is closed and later events for the
// same tenant are dropped. Every tenant channel is closed exactly once by the
// time routing finishes.
//
// Examples:
//
//	events (a,p1),(a,p2 final),(a,p3) => a: p1 p2, closed
//	events (a,p1)                     => a: p1, closed
//	events (b,p1) with no b route     => dropped
func RouteEvents(events []Event, routes map[string]chan string) {
	for _, event := range events {
		route, ok := routes[event.Tenant]
		if !ok {
			continue
		}

		route <- event.Payload

		if event.Final {
			close(route)
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}
	}

	for _, route := range routes {
		close(route)
	}
}
