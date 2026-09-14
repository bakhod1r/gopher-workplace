# The Metrics Sink That Stopped the World

**Level:** senior  
**Topic:** 06-design-patterns-in-go — pub/sub

## Context

The broker feeds a metrics sink from the request path. The subscribers are
best-effort by design: `SubBuffer` messages of slack, and after that they are
supposed to lose messages rather than hold anybody up. That is written down in
the doc comment.

In production the sink's consumer goroutine stalls — a slow flush, a blocked
write, whatever — and within seconds every request handler in the process is
parked. Not slow: parked. Latency graphs go vertical for a subsystem nobody
considers load-bearing.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[pubsubdropbug.go](pubsubdropbug.go). Find it and fix it.

Required behaviour of `Publish`:

- it never waits for a subscriber — publishing costs the same whether the
  subscribers are draining or stalled;
- a subscription with room receives the message and counts as `Delivered`;
- a subscription whose buffer is full is skipped: the message is dropped, its own
  `Dropped` counter goes up, and the `Stats` say so;
- a stalled subscriber must not affect the others, and its queued messages must
  not be disturbed;
- delivery resumes for a subscriber that catches up;
- a closed broker delivers nothing and returns `ErrClosed`.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
b.Publish("metrics", "1")
Output: Stats{Delivered: 1}, nil
```

**Example 2:**

```
// one subscriber's buffer is full, nobody receiving
b.Publish("metrics", "overflow")
Output: Stats{Delivered: 0, Dropped: 1}, nil — returns immediately
```

**Example 3:**

```
// stalled subscriber plus a healthy one
b.Publish("metrics", "x")
Output: Stats{Delivered: 1, Dropped: 1}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pub/sub delivery policy** | Best-effort and at-least-once are different systems. Which one you have is decided by a single line in the publisher. |
| 2 | **Blocking sends** | `ch <- v` on a full buffered channel parks the sender indefinitely. Inside a fan-out loop, one stalled receiver stops every remaining subscriber too. |
| 3 | **Non-blocking send** | `select { case ch <- v: default: }` is the whole of "drop instead of wait". |
| 4 | **Blocking while holding a lock** | The send happens under `b.mu`, so a parked publisher freezes `Subscribe`, `Count` and `Close` as well — the outage spreads past the topic. |
| 5 | **Isolation between subscribers** | A fan-out loop must be able to skip one participant; anything that can block turns "one slow consumer" into "all consumers". |
| 6 | **Counting what you drop** | Silent loss is indistinguishable from a bug. `Dropped` is what makes a best-effort policy auditable. |
| 7 | **Testing for liveness** | Assert that a call *returns*, not just what it returns: run it in a goroutine and race it against a timer. |

## Hint

One statement in the fan-out loop can park the publisher. There is a form of it
that cannot.

## Validate

```bash
make verify
```
