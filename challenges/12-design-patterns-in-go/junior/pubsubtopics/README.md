# Topic Broker

**Level:** junior  
**Topic:** 12-design-patterns-in-go — pub/sub

## Context

The order service used to call the shipping service, the audit service, and the
email service by hand — three call sites to edit every time a fourth listener
appeared. A broker breaks that coupling: publishers name a *topic*, subscribers
ask the broker for a channel on that topic, and neither side knows the other.

## Task

Implement the stub(s) in [pubsubtopics.go](pubsubtopics.go):

1. Implement `NewBroker`, returning a broker with an initialised topic map.
2. Implement `Subscribe`, which creates a channel buffered with `SubBuffer`
   slots, records it under the topic, and returns it as a receive-only channel.
   Every call is a separate subscription.
3. Implement `Publish`, which sends the message to every subscriber of the topic
   and returns how many it delivered to. An unknown topic delivers nothing and
   returns `0`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  b := NewBroker(); ch := b.Subscribe("orders"); b.Publish("orders", "42")
Output: 1, and <-ch == "42"
```

**Example 2:**

```
Input:  two Subscribe("orders") calls, then b.Publish("orders", "hello")
Output: 2 — each channel receives its own copy of "hello"
```

**Example 3:**

```
Input:  b := NewBroker(); b.Publish("nobody-here", "x")
Output: 0      // publishing into an empty topic is not an error
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pub/sub pattern** | The broker sits between publisher and subscriber so neither holds a reference to the other. |
| 2 | **Topics as map keys** | `map[string][]chan string` gives one independent subscriber list per topic. |
| 3 | **Channel direction** | Returning `<-chan string` hands out receive-only access; the broker keeps the writable end. |
| 4 | **Buffered channels** | A buffer lets `Publish` return before the subscriber has read, up to `SubBuffer` messages. |
| 5 | **Fan-out** | One publish becomes N sends — the message is copied to every subscriber, not consumed by the first. |
| 6 | **Zero value of a map** | A nil map reads fine but panics on write, so the constructor has to make it. |

## Hint

`Subscribe` owns both ends of the channel for a moment: it keeps the `chan string`
in the map and gives the caller the `<-chan string` view of the same channel.

## Validate

```bash
make verify
```
