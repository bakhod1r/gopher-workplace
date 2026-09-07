// Package ingestpause — Gopher Workplace challenge.
package ingestpause

// Event is one ingested telemetry event.
type Event struct {
	ID int
}

// Pump forwards events from in to out, obeying the operator's pause switch: a
// true on pause stops intake, a false resumes it. Pausing is implemented by
// removing the intake case from the select — a nil channel blocks forever — so
// the pump keeps serving the control channel while paused. Pump returns the
// number of events forwarded once in is drained.
//
// Examples:
//
//	pause <- true; pause <- false => intake stops, then resumes
//	in closed                     => out is closed and the count returned
func Pump(in <-chan Event, pause <-chan bool, out chan<- Event) int {
	src := in
	n := 0
	for {
		select {
		case e, ok := <-src:
			if !ok {
				close(out)
				return n
			}
			out <- e
			n++
		case p, ok := <-pause:
			if !ok {
				pause = nil
				continue
			}
			// CHANGE CODE BELOW THIS LINE
			if p {
				src = nil
			}
			// CHANGE CODE ABOVE THIS LINE
		}
	}
}
