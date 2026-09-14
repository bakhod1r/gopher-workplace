# The Subscriber That Wouldn't Leave

**Level:** senior  
**Topic:** 12-design-patterns-in-go — pub/sub

## Context

The broker feeds websocket connections: each one subscribes on open and
unsubscribes on close, thousands of times an hour. It ran fine in staging with
one client. In production, with several clients per topic, the reports are
strange and inconsistent: some connections receive the same message twice,
`Count` drifts upward, and every so often the process dies with

```
panic: send on closed channel
```

`Subscribe`, `Publish` and `Close` are all correct. Everything wrong happens on
the way out.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[pubsubunsubbug.go](pubsubunsubbug.go). Find it and fix it.

Required behaviour of `Unsubscribe`:

- after it returns the broker never delivers to that subscription again, and
  `Count` does not include it;
- the other subscribers of the topic keep receiving, **exactly once each**, in
  their existing order;
- the subscription's channel is closed exactly once, so a `range` loop over it
  ends;
- it is idempotent, and safe on a broker that is already closed;
- when the last subscriber of a topic leaves, the broker retains nothing for it
  (`Retained` returns 0) — a process that churns subscriptions must not grow.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a, b, c := sub(), sub(), sub(); b.Unsubscribe()
broker.Publish("orders", "x")
Output: 2 — a and c, once each
```

**Example 2:**

```
s.Unsubscribe(); s.Unsubscribe()
Output: no panic, Count("orders") == 0
```

**Example 3:**

```
for range 1000 { b.Subscribe("orders").Unsubscribe() }
b.Retained("orders")
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pub/sub subscription lifetime** | Detaching is half the pattern; a broker that only ever grows is a leak with a message bus attached. |
| 2 | **Slices are views, not containers** | A slice header is length, capacity and a pointer. Shortening a local copy changes the local header — and nothing the map holds. |
| 3 | **`append(s[:i], s[i+1:]...)`** | It shifts elements *inside the shared backing array*. The removal is real for the value it returns and invisible to any other header over the same array. |
| 4 | **Store the result** | Every slice operation that can reallocate — `append`, `slices.Delete` — returns the new header, and dropping it is the whole bug class. |
| 5 | **Duplicate tails** | After an in-place shift, the old header's last element appears twice: one subscriber receives the message twice. |
| 6 | **Closed-channel sends** | Delivering to a subscription that has been closed panics, and a panic in the publisher takes the process, not the subscriber. |
| 7 | **Map hygiene** | Removing the last element of a per-key slice should remove the key too, or the map grows with the churn. |

## Hint

The loop computes the right answer. Ask where that answer is stored.

## Validate

```bash
make verify
```
