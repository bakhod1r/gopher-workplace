# Hot Select

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The follower tails a replication stream and applies every event it sees. The stream is slow by design — a few events per second on a quiet cluster — and the follower shares its process with the write path. Idle time must therefore be spent *parked*: a follower that spins through the gaps steals a core from user traffic while doing nothing.

The code in [hotselect.go](hotselect.go) compiles, applies every event and stops on cancel. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Follow` so that:

1. Every event is applied and the applied count is returned when the stream closes.
2. Cancellation still stops the follower promptly.
3. Over 100ms of mostly idle time the loop runs a handful of times, not hundreds of thousands.
4. Nothing is left running afterwards.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
f.Follow(closed(1,2,3), never)  => 3, Loops() in single digits
```

**Example 2:**

```
f.Follow(empty-closed, never)   => 0
```

**Example 3:**

```
send 1, send 2, close(cancel)   => Follow returns 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`select` blocks by default** | With no `default` arm it parks the goroutine until an arm is ready — that is the feature. |
| 2 | **What `default` means** | "Do this if nothing is ready *right now*" — it turns a wait into a poll. |
| 3 | **`runtime.Gosched` is not sleep** | It yields the P and comes straight back; the loop still burns the core. |
| 4 | **Idle cost is a real budget** | Correct output plus a saturated core is a failed design at staff level. |

## Hint

Both real arms are correct. Which arm is chosen when the quiet stream has nothing to say for the next 20 milliseconds?

## Validate

```bash
make verify
go test -race ./...
```
