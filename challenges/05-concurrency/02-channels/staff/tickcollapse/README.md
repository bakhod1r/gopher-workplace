# Tick Collapse

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

A gauge reports a *level* — queue depth, temperature, connection count — not an event. A reading that has been superseded is worthless: nobody wants the queue depth from four seconds ago. The forwarder between the sampler and the slow consumer therefore has two jobs: never hold the producer up, and hand the consumer the newest reading whenever it is ready for one.

The code in [tickcollapse.go](tickcollapse.go) compiles, forwards every reading and closes correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Collapse` so that:

1. The producer is never blocked by a slow consumer.
2. Superseded readings are dropped, not queued — the consumer sees far fewer readings than were produced.
3. Readings only ever move forward, and the final reading is always delivered.
4. `out` is closed once the source has closed and the last reading has been handed over.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
src: 0,1,2 with a consumer that keeps up   => 0,1,2 (or a subset ending in 2)
```

**Example 2:**

```
src: 0..199_999, consumer reads ~1/ms      => a few hundred recent readings, last is 199_999
```

**Example 3:**

```
src closes with no readings                => out closes, nothing delivered
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Send as a `select` arm** | `case out <- latest:` fires only when the consumer is actually ready. |
| 2 | **Conflating vs queueing** | Levels are overwritten; events are queued. Choosing wrongly is a design bug, not a slow path. |
| 3 | **Holding local state** | The forwarder keeps the newest value and a "have something" flag — that is the whole buffer. |
| 4 | **Draining at close** | The last level still has to be delivered before `out` closes. |

## Hint

`out <- v` waits for the consumer. What is happening to the producer meanwhile — and what is the value it is trying to publish worth by the time the consumer takes it?

## Validate

```bash
make verify
go test -race ./...
```
