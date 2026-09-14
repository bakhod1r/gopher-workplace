// Package failoverswitch — Gopher Workplace challenge.
package failoverswitch

// ReadWithFailover reads market ticks from the primary feed and, when the
// primary closes, continues on the standby feed. Ticks are returned in the
// order they were read, primary first. When both feeds are exhausted the
// function returns.
//
// Examples:
//
//	primary t1,t2 standby t3 => [t1 t2 t3]
//	primary (closed) standby t3 => [t3]
//	primary t1 standby (closed) => [t1]
func ReadWithFailover(primary, standby <-chan string) []string {
	// CHANGE CODE BELOW THIS LINE
	var active <-chan string
	// CHANGE CODE ABOVE THIS LINE

	spare := standby

	var ticks []string
	for {
		tick, ok := <-active
		if !ok {
			if spare == nil {
				return ticks
			}
			active, spare = spare, nil
			continue
		}
		ticks = append(ticks, tick)
	}
}
