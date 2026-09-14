# Backpressure, spelled out

**Level:** middle  
**Topic:** 06-design-patterns-in-go — pub/sub

## Context

Every pub/sub system has an answer to "the subscriber is not keeping up". Most
have it by accident: an unbounded queue that grows until the process dies, or a
blocking send that lets one stalled consumer freeze the publisher. Neither was
chosen, so neither is documented, and both surface first in production.

Here the policy is part of the subscription. A metrics feed wants the newest
values and will happily lose old ones; an audit feed wants the oldest and will
lose the new; a pipeline stage wants neither and accepts being slowed down. The
broker supports all three because it cannot know which is right.

## Task

Implement the stubs in [pubsubbuffer.go](pubsubbuffer.go):

1. `Subscribe` — build the subscription with the requested buffer (negative means
   0) and policy, and record it under the topic.
2. `Publish` — apply each subscription's policy and return `Stats`:
   - room available: delivered;
   - full + `DropNewest`: discard the new message, count a drop, no delivery;
   - full + `DropOldest`: evict the oldest, deliver the new, count both;
   - full + `Block`: wait for the subscriber.
3. `Backlog` — queued but not yet received, without consuming anything.

Per-subscription `Dropped` counters are independent: a full neighbour must not
change anyone else's numbers.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
s := b.Subscribe("prices", 2, DropNewest)
b.Publish("1"); b.Publish("2"); b.Publish("3")
Output: subscriber receives 1, 2 — Stats{Delivered:0, Dropped:1} for the third
```

**Example 2:**

```
s := b.Subscribe("prices", 2, DropOldest)   // same three publishes
Output: subscriber receives 2, 3 — Stats{Delivered:1, Dropped:1} for the third
```

**Example 3:**

```
s := b.Subscribe("prices", 1, Block)
b.Publish("1"); go b.Publish("2")
Output: the second Publish returns only once the subscriber receives "1"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Backpressure** | Somebody always pays for a slow consumer: the message, the ordering, or the publisher's latency. Choosing which is the design work. |
| 2 | **Non-blocking send** | `select` with `default` turns "send" into "send if there is room", which is the whole of `DropNewest`. |
| 3 | **Evict-then-send** | `DropOldest` is a non-blocking *receive* to free a slot, followed by the send — two operations, one policy. |
| 4 | **Buffer size as a decision** | The buffer is how much lateness is tolerated before the policy fires; 0 means none. |
| 5 | **Per-subscriber policy** | Policy belongs to the consumer, not the broker: one topic can feed a metrics sink and an audit log at once. |
| 6 | **Observability of loss** | Silent drops are indistinguishable from bugs. The counter is what makes the policy auditable. |
| 7 | **`len` vs `cap` on channels** | `len` is the current backlog, `cap` the buffer size — the two numbers a queue is diagnosed with. |

## Hint

All three policies are the same `select` on `s.C <- msg` with a `default`; the
policies differ only in what the `default` branch does before giving up.

## Validate

```bash
make verify
```
