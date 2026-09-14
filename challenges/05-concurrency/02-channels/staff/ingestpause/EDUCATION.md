# Ingest Pause Switch

## Intuition

Go gives nil channels a deliberately useful behaviour: a send or receive on one blocks forever. Inside a `select`, "blocks forever" means "this case can never be chosen", so assigning `nil` to a channel variable is how you *disable a case at runtime* — no extra flag, no second loop, no branching in the hot path.

The edge is that the variable you overwrote was your only handle on the channel. `nil` is not a mode you toggle; it is the destruction of a reference. Re-enabling the case requires a saved copy of the original channel, which is why the pump keeps `in` as the parameter and works through the local `src`.

The planted code implements only half of a two-state machine: it can enter the paused state and has no transition out. And because the pause is invisible — no error, no panic, the control channel still responds — the pump looks perfectly healthy while forwarding nothing at all. Once the control channel is closed too, `pause` also goes nil and the `select` has no live case whatsoever: the goroutine parks permanently, which is what the goroutine-ceiling checks are there to expose.

## Approach

1. Keep `src := in` at the top: that saved reference is what makes resuming possible.
2. In the pause branch, handle both states explicitly: `if p { src = nil } else { src = in }`.
3. Everything else stays — the two-value receives, `close(out)` on drain, and the returned count.

## Solution

```go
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
			if p {
				src = nil
			} else {
				src = in
			}
		}
	}
}
```

## Walkthrough

- `TestPumpForwardsWithoutPausing` passes under the planted code — the bug is invisible until somebody resumes, which is exactly why it reached production.
- `TestResumeRestartsIntake` is the direct statement: 50 events, pause, resume, 50 more. The planted pump forwards the first 50 and then nothing, so `waitFor` reports "51 events forwarded, want 100 — the pump stalled" after a bounded wait rather than hanging.
- `TestManyPauseCycles` runs the switch 50 times. Correct code returns to forwarding every cycle; a one-way door fails on the first.
- `TestPauseWhileFlowingThenResume` queues 2,500 events *into the buffer while paused* and then resumes, checking the backlog drains. Pausing must not lose the events that arrived meanwhile.
- `TestScaleAndGoroutineCeiling` pumps 100,000 events with a pause/resume every 10,000, bounding `runtime.NumGoroutine()` throughout. The deadline turns a permanently parked pump into a clean failure with a count, and the goroutine ceiling rules out spawning a helper per pause cycle.

## Pitfalls

- **Handling only `if p`.** The planted defect: a pause with no matching resume.
- **`src = nil` without keeping `in`.** If the parameter were shadowed or reassigned there would be nothing to restore, and the resume branch could not be written at all.
- **Using a `paused bool` and `if !paused { … }` around a blocking receive.** The flag is only consulted between receives; while parked in `<-src` the pump cannot see it, so a pause would not take effect until the next event arrives — the opposite failure.
- **Draining `in` into a side buffer while paused.** That is not a pause: intake continues, memory grows, and the upstream producer feels no backpressure.
- **Setting `pause = nil` on close and then having no live cases.** Correct code still has `src`; the planted code has neither and parks forever — a deadlock the runtime cannot report, because other goroutines are still running.
- **Assuming `select` skips nil cases as a special case.** It does not need to: the case is simply never ready, which is the same thing and is why the idiom works.
