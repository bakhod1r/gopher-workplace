# Fan-out Cancel

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

Config updates are broadcast to every subscriber — dashboards, sidecars, agents. Subscribers are independent and untrusted with the bus's liveness: one of them paused in a debugger, blocked on its own I/O, or simply gone must not stop the others from seeing the update.

Each subscriber gets a small buffer. Lagging past that buffer is the subscriber's problem: its update is dropped and counted, and the broadcast moves on.

The code in [fanoutcancel.go](fanoutcancel.go) compiles and delivers correctly whenever everybody is keeping up. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Publish` so that:

1. Every subscriber with room receives the update, in order.
2. A subscriber whose buffer is full has the update dropped, counted in `Dropped()`.
3. `Publish` never blocks, whatever the subscribers are doing.
4. 5_000 updates into 1_000-deep buffers leave each subscriber holding the first 1_000.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b := NewBus(3, 1); b.Publish(7)      => every subscriber holds 7
```

**Example 2:**

```
NewBus(1, 1); Publish(1); Publish(2) => subscriber holds 1, Dropped() == 1
```

**Example 3:**

```
one subscriber never reads          => the others still get every update
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Blocking send couples peers** | One slow receiver becomes every publisher's latency. |
| 2 | **Non-blocking send** | `select` + `default` is how a broadcast stays independent of its audience. |
| 3 | **Bounded buffers are a policy** | The buffer size is the lag the bus promises to absorb — past it, dropping is the contract. |
| 4 | **Count what you drop** | A silent drop is indistinguishable from a bug; the counter is what makes it operable. |

## Hint

The loop visits subscribers one at a time. What is the second subscriber waiting on while the first one's buffer is full?

## Validate

```bash
make verify
go test -race ./...
```
