# Control Channel Starvation

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The ingest worker pumps telemetry events and also listens for operator commands — flush, rotate, drain. In production the event channel is *saturated*: there is always another event ready, every time the worker looks.

Somebody wanted events to take priority, and wrote the loop as a nested `select` with a `default`: try events first; only if there is no event, look at commands. It is a perfectly ordinary way to express a priority, and under load it means an operator's `flush` is never seen at all — the worker looks healthy, processes millions of events, and simply never responds.

The code in [controlstarve.go](controlstarve.go) compiles and handles both channels correctly when the load is light. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. A command sent while events are flowing is handled within a **bounded number of events**, not eventually.
2. 500 queued commands are all handled while the event channel stays permanently ready.
3. Events are still processed, and `Stats` counts both accurately.
4. `Run` returns when either channel is closed.
5. With both channels empty the loop **blocks** rather than spinning — no busy-wait burning a core.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
events flowing, one command sent => the command is handled within a few events
```

**Example 2:**

```
500 queued commands under an event flood => all 500 are handled
```

**Example 3:**

```
both channels empty => the worker parks until something arrives
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`select` chooses fairly** | Among *ready* cases in one `select`, the runtime picks uniformly at random — that randomness is what prevents starvation. |
| 2 | **`default` destroys fairness** | It turns the `select` into "this case or nothing", so a permanently-ready case is taken every single time. |
| 3 | **Nested selects are a priority scheme** | Priority and starvation are the same mechanism seen from two sides. |
| 4 | **Saturation is the normal case** | A channel that is always ready is not an edge case for a busy worker; it is the steady state. |
| 5 | **`default` also means "never block"** | With both channels empty the loop spins hot instead of parking. |

## Hint

Ask how often the outer `default` arm is reached when an event is ready every single time the `select` is evaluated — and what that implies for the arm that handles commands.

## Validate

```bash
make verify
go test -race ./...
```
