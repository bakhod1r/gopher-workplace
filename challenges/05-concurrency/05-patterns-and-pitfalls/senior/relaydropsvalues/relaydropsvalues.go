// Package relaydropsvalues — Gopher Workplace challenge.
package relaydropsvalues

// RelayEvents streams the ingest feed through a relay stage that tags every
// event for the downstream sink, and returns everything the sink received.
//
// The relay must not lose events: the sink is an audit stream, and back
// pressure is the correct response to a slow consumer.
//
// Examples:
//
//	RelayEvents(["a" "b"], tag) => ["t:a" "t:b"]
//	RelayEvents(["a"], tag)     => ["t:a"]
//	RelayEvents(nil, tag)       => []
func RelayEvents(events []string, tag func(string) string) []string {
	out := []string{}
	if len(events) == 0 {
		return out
	}

	src := make(chan string)
	go func() {
		defer close(src)
		for _, e := range events {
			src <- e
		}
	}()

	relayed := make(chan string)
	go func() {
		defer close(relayed)
		for e := range src {
			// CHANGE CODE BELOW THIS LINE
			select {
			case relayed <- tag(e):
			default:
			}
			// CHANGE CODE ABOVE THIS LINE
		}
	}()

	for e := range relayed {
		out = append(out, e)
	}
	return out
}
