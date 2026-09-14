# Ingest Pause Switch

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The ingest pump forwards telemetry events and gives operators a pause switch, used during index maintenance and incident triage. Pausing is implemented with the idiomatic trick: assign `nil` to the local channel variable, and that `select` case can never fire again, because a receive on a nil channel blocks forever. The pump keeps serving its control channel and simply stops taking events.

It is an elegant idiom with a sharp edge. `nil` is not a flag you can toggle back by accident — the only thing that can restore the case is code that puts the original channel back.

The code in [ingestpause.go](ingestpause.go) compiles, pauses exactly as documented, and passes any test that never resumes. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Pump` so that:

1. A `false` on the pause channel **resumes** intake — events flow again.
2. Fifty pause/resume cycles all work, not just the first.
3. Events queued while paused are forwarded once intake resumes; nothing is lost.
4. `Pump` returns the total forwarded and closes `out` when `in` is drained.
5. 100,000 events pump across pause cycles with a **bounded goroutine count** (`runtime.NumGoroutine()`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
pause <- true; pause <- false => intake stops, then resumes
```

**Example 2:**

```
50 pause/resume cycles, 20 events each => all 1000 events forwarded
```

**Example 3:**

```
in closed => out is closed and the forwarded count returned
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Receiving from a nil channel blocks forever** | That is what disables a `select` case — and why it is permanent unless you undo it. |
| 2 | **A `select` case is its channel operand** | Switching a case on and off means switching the variable between `nil` and the real channel. |
| 3 | **Keep the original reference** | Once the variable is `nil`, the only way back is a copy of the channel you saved. |
| 4 | **Every state transition needs both directions** | A pause path without a resume path is a one-way door. |
| 5 | **Deadlock by omission** | With intake nil and the control channel drained, the `select` has no live case at all. |

## Hint

The pause branch takes the intake case out of the `select`. Ask what puts it back — and what the `select` still has to choose from once the control channel is also gone.

## Validate

```bash
make verify
go test -race ./...
```
