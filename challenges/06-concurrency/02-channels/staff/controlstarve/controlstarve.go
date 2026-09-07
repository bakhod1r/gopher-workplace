// Package controlstarve — Gopher Workplace challenge.
package controlstarve

// Command is an operator instruction to the ingest worker.
type Command struct {
	Name string
}

// Stats reports what a Run consumed.
type Stats struct {
	Events   int
	Commands int
}

// Run pumps telemetry events while staying responsive to operator commands.
// The events channel is saturated — there is always another event ready — so
// the loop must not let it monopolise the worker: a command sent while events
// are flowing has to be picked up promptly, not after the flood has drained.
// Run stops when either channel is closed.
//
// Examples:
//
//	events flowing, one command sent => the command is handled within a few events
//	events closed                    => Run returns its stats
func Run(events <-chan int, commands <-chan Command, onEvent func(int), onCommand func(Command)) Stats {
	var st Stats
	for {
		// CHANGE CODE BELOW THIS LINE
		select {
		case e, ok := <-events:
			if !ok {
				return st
			}
			onEvent(e)
			st.Events++
		default:
			select {
			case c, ok := <-commands:
				if !ok {
					return st
				}
				onCommand(c)
				st.Commands++
			default:
			}
		}
		// CHANGE CODE ABOVE THIS LINE
	}
}
