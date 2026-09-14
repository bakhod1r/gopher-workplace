# Closing the broker

**Level:** middle  
**Topic:** 06-design-patterns-in-go — pub/sub

## Context

Shutdown is where channel-based pub/sub goes wrong. Subscribers sit in
`for msg := range ch`, so somebody has to close those channels or the loops never
end. But "close on shutdown" collides with two other facts: sending on a closed
channel panics, and closing a closed channel panics. One owner, closing once, is
the whole discipline — here the broker owns every channel it handed out.

## Task

Implement the stubs in [pubsubclose.go](pubsubclose.go):

1. `Subscribe` — on an open broker, create a `SubBuffer`-buffered channel, record
   it under the topic and return it. On a closed broker, hand back an
   already-closed channel so a late subscriber's range loop ends immediately.
2. `Publish` — deliver to every subscriber of the topic and return how many
   received it; on a closed broker deliver nothing and return `(0, ErrClosed)`.
3. `Close` — close every subscriber channel exactly once and mark the broker
   closed. Idempotent: a second `Close` does nothing and panics nothing.

Messages already sitting in a subscriber's buffer must stay readable after `Close`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
b := NewBroker(); ch := b.Subscribe("orders")
b.Publish("orders", "42")
Output: 1, nil — and <-ch is "42"
```

**Example 2:**

```
b.Publish("orders", "a"); b.Publish("orders", "b"); b.Close()
for m := range ch { ... }
Output: "a", "b", then the loop ends
```

**Example 3:**

```
b.Close(); b.Publish("orders", "late")
Output: 0, ErrClosed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pub/sub pattern** | Publishers name a topic, not a receiver; the broker owns the mapping and the channel lifetimes. |
| 2 | **Channel ownership** | Exactly one party closes a channel — the one that created it. Ownership is a design decision, not a convention. |
| 3 | **Close semantics** | Closing signals "no more sends". Buffered values already sent are still received; receives after that give the zero value with `ok == false`. |
| 4 | **Panics you must design out** | Send on closed and double close both panic and are not recoverable in practice — the `closed` flag exists to make them unreachable. |
| 5 | **Idempotent shutdown** | `Close` runs from `defer`, from signal handlers, and from tests; twice must equal once. |
| 6 | **Buffered channels** | `SubBuffer` decouples publisher from subscriber for a bounded burst — beyond it, a send blocks. |
| 7 | **Sentinel errors** | `ErrClosed` is compared with `errors.Is`, so return it (or wrap it), never a fresh `errors.New` with the same text. |

## Hint

The late-subscriber channel must not be added to `subs` — if it is, the next
`Close` closes it a second time.

## Validate

```bash
make verify
```
