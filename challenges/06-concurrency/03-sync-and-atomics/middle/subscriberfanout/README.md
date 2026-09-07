# Event Topic Fan-Out

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

An in-process event bus lets components react to domain events without knowing about each other. Subscriptions are registered at start-up and occasionally churn; publishing happens on every request. That asymmetry is what an `RWMutex` is for.

The part that catches people out is the delivery loop. A handler is *arbitrary code written by someone else*: it may be slow, it may block, and it may perfectly reasonably subscribe to the same topic while handling an event. Run handlers while holding the topic's lock and all three of those become a stall or an outright deadlock — a self-inflicted one, discovered in production. So `Publish` takes a snapshot of the handler set under the read lock, releases it, and only then calls anybody.

## Task

Implement the exported function(s) in [subscriberfanout.go](subscriberfanout.go) so that:

1. `NewTopic` initialises the subscriber map.
2. `Subscribe` rejects a nil handler with id 0, takes an id from the atomic counter, and inserts under the **write** lock.
3. `Unsubscribe` deletes under the write lock and reports whether the id was registered.
4. `Publish` copies the handlers into a slice under the **read** lock, releases the lock, then runs each handler, counting deliveries, and returns how many ran.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  tp := NewTopic(); tp.Subscribe(f); tp.Subscribe(g); tp.Publish("order.created")
Output: 2
```

**Example 2:**

```
Input:  id := tp.Subscribe(f); tp.Unsubscribe(id); tp.Unsubscribe(id)
Output: true, then false
```

**Example 3:**

```
Input:  a handler that itself calls tp.Subscribe(...) during delivery
Output: it works — Publish holds no lock while handlers run
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **RWMutex** | Concurrent publishes share the read lock; only churn takes the write lock. |
| 2 | **Snapshot, then call out** | Never invoke a caller-supplied function while holding a lock. |
| 3 | **Reentrancy** | Go's mutexes are *not* reentrant: a handler that re-locks the topic deadlocks permanently. |
| 4 | **Stable subscription ids** | An atomic counter gives ids that never repeat, so a stale `Unsubscribe` cannot remove somebody else. |
| 5 | **Ranging a map is unordered** | Delivery order is unspecified; nothing may depend on it. |

## Hint

Allocate the snapshot with `make([]func(string), 0, len(t.subs))` inside the read lock, fill it, `RUnlock`, and *then* loop. The snapshot is the point: subscribers that arrive mid-publish are simply picked up by the next publish.

## Validate

```bash
make verify
go test -race ./...
```
