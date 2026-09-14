# Regional Event Router

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

One order-event stream feeds several regional projections, each with its own consumer goroutine. The router splits the stream by the region tag so each consumer only sees its own traffic, and events for a region nobody subscribes to are discarded rather than backing up the bus.

## Task

Implement the stubbed function in [partitionrouter.go](partitionrouter.go) so that:

1. Each name in `regions` gets exactly one channel in the returned map — duplicate names share one channel.
2. Events are delivered to the channel for their region, in arrival order.
3. An event for an unlisted region is dropped, and the stream keeps flowing.
4. Every returned channel is closed once `events` is drained, including regions that saw nothing.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  events (e1,eu),(e2,us),(e3,eu), regions eu,us
Output: eu: e1 e3 | us: e2
```

**Example 2:**

```
Input:  events (e1,ap),(e2,eu), regions eu
Output: eu: e2   (the ap event is dropped)
```

**Example 3:**

```
Input:  events (none), regions eu
Output: eu: (nothing, channel closed)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Two views of one channel | Keep `map[string]chan Event` internally to send and close; hand back `map[string]<-chan Event` so consumers cannot. |
| 2 | Closing a fan-out set | One `defer` closes every route, so an early return can never strand a consumer's `range`. |
| 3 | Coupled backpressure | With unbuffered routes one slow consumer stalls the router. That is the trade: bounded memory, shared fate. |
| 4 | Map lookup as routing table | The comma-ok lookup both finds the route and answers "is this region subscribed?". |

## Hint

Build both maps in one pass, then start a single dispatcher goroutine whose `defer` ranges over the writable map and closes each channel. Send only when the comma-ok lookup succeeds.

## Validate

```bash
make verify
```
