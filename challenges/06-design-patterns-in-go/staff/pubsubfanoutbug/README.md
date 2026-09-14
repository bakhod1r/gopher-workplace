# Delivered to a Closed Channel

**Level:** staff  
**Topic:** 12-design-patterns-in-go — pub/sub

## Context

Delivery deliberately happens outside the broker's lock, so one slow subscriber
cannot freeze the broker. That decision has a consequence: between the moment a
publisher copies the subscriber list and the moment it delivers, a connection can
close and take its subscription with it.

In production that window is a few microseconds and it is hit several times a
day:

```
panic: send on closed channel
```

on a publisher goroutine, in a request handler, taking the process down. The
subscriber did nothing wrong; it unsubscribed, which is the supported thing to do.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[pubsubfanoutbug.go](pubsubfanoutbug.go). Find it and fix it.

Required behaviour of `deliver`:

- a live subscription with room takes the message and reports `true`;
- a subscription whose buffer is full is skipped and reports `false` — never
  waited for;
- a **closed** subscription reports `false` and is never sent on, however the
  close and the delivery interleave;
- it stays cheap: no broker-wide lock, so publishers still run concurrently.

The graded test forces the exact interleaving with a hook, and the churn tests run
thousands of publish/unsubscribe pairs under `-race`.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
s.deliver("x")            // live, room available
Output: true
```

**Example 2:**

```
s.Unsubscribe(); s.deliver("x")
Output: false — no panic
```

**Example 3:**

```
// unsubscribe runs between the snapshot and the delivery
b.Publish("orders", "x")
Output: 0, nil — and the process survives
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Channel close is a send-side event** | Only a sender may close, and after closing, *every* sender must know. The rule scales badly when senders are spread across goroutines. |
| 2 | **Snapshot staleness** | Copying the list under the lock makes iteration safe; it does not make the *entries* still valid. A pointer in the snapshot can be torn down mid-loop. |
| 3 | **Per-object locks** | The subscription — not the broker — owns the invariant "closed ⇒ no more sends", so the guard belongs on the subscription. |
| 4 | **`select`+`default` does not help** | A non-blocking send on a closed channel panics exactly like a blocking one. It solves fullness, not liveness. |
| 5 | **Blast radius** | The panic fires on the publisher, i.e. in an unrelated request handler. Nothing recovers a panic in another goroutine's stack. |
| 6 | **Lock ordering** | `Unsubscribe` releases the broker lock before touching the subscription's; `deliver` takes only the subscription's. Two locks, never nested the other way, so no deadlock. |
| 7 | **Deterministic race tests** | A hook that forces the interleaving turns "fails a few times a day" into "fails every run" — far more useful than hoping `-race` catches it. |

## Hint

`shutdown` takes a lock before it closes the channel. Ask which other function
sends on that channel, and what it takes.

## Validate

```bash
make verify
```
