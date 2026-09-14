# Control Channel Starvation

## Intuition

A single `select` with several ready cases picks one **uniformly at random**. That is not a detail of the implementation — it is a specified property, and it exists precisely to stop one busy channel from monopolising a loop. Fairness is free, as long as you let the `select` see all the cases at once.

Nesting the cases takes that away. `select { case <-events: … default: select { case <-commands: … } }` says: *look at events; only if events has nothing, consider commands*. That is a strict priority, and strict priority plus a permanently-ready high-priority channel is the definition of starvation. The worker is not stuck, not deadlocked, not slow — it is running at full speed and will never look at the control channel again for as long as the flood lasts.

The second, quieter cost is the `default` arm itself. When both channels happen to be empty, the loop does not park; it spins, evaluating the `select` millions of times a second and burning a core to discover there is nothing to do.

## Approach

1. Collapse the nested `select`s into **one** `select` with both receive cases as siblings.
2. Drop both `default` arms. With no `default`, the `select` blocks when nothing is ready — the worker parks instead of spinning — and chooses fairly when both are ready.
3. Keep the two-value receive on each case so a closed channel ends the run rather than yielding zero values forever.

## Solution

```go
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
		select {
		case e, ok := <-events:
			if !ok {
				return st
			}
			onEvent(e)
			st.Events++
		case c, ok := <-commands:
			if !ok {
				return st
			}
			onCommand(c)
			st.Commands++
		}
	}
}
```

## Walkthrough

- The tests use a **pre-filled** events channel — two million buffered values, never closed — rather than a producer goroutine. That matters: with a producer, the buffer occasionally empties and the buggy `default` arm gets a chance to run, so the starvation would be intermittent. Pre-filling makes the events case ready on *every* evaluation, so the failure is deterministic.
- `TestCommandIsNotStarved` lets the worker settle into the flood, sends one command, and then allows a budget of 200,000 further events for it to be noticed. The fixed version handles it within a handful — each `select` gives it roughly even odds. The planted version never reaches the command case at all and the budget expires.
- `TestManyCommandsUnderLoad` queues 500 commands against the same flood; the fair `select` interleaves them naturally, taking roughly one command per two events until the queue is empty.
- `TestBlocksWhenIdle` covers the `default`-removal half. Both channels are unbuffered and empty, so the worker must be parked *inside* the `select`; the test then does `ev <- 7`, an unbuffered send that can only complete if a receiver is genuinely waiting on the other side.
- Every test finishes by closing a channel and checking `Run` returns, so the two-value receives cannot be dropped in the fix.

## Pitfalls

- **A nested `select` with `default` for priority.** The planted defect. Priority over a saturated channel *is* starvation.
- **Keeping the `default` but checking commands "every N events".** It works until the ratio changes, buries a magic constant in the hot loop, and still spins when idle.
- **Reversing the nesting** so commands take priority. Now a busy control channel starves telemetry — the same bug pointed the other way.
- **Removing the two-value receive.** A closed channel is permanently ready, so the loop would spin forever handing zero-valued events to `onEvent`.
- **Assuming `select` evaluates cases top to bottom.** It does not; it evaluates all channel operands, then picks a ready case at random. Source order carries no meaning.
- **Reaching for a mutex or a priority queue.** The primitive already provides fairness — the bug was in preventing it from being used.
- **Testing with a live producer only.** The buffer momentarily empties, the `default` arm runs, commands get through, and the test goes green on code that starves in production.
