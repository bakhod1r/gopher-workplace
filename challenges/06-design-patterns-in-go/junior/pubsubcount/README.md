# Counting Subscribers

**Level:** junior  
**Topic:** 12-design-patterns-in-go — pub/sub

## Context

The broker works, but nobody can see into it. Ops wants a `/debug/topics`
endpoint: which topics are live, how many listeners each has, and how many
subscriptions the process holds in total. That means the broker has to answer
questions about its own routing table without disturbing it.

## Task

Implement the stub(s) in [pubsubcount.go](pubsubcount.go):

1. Implement `Subscribe`, which creates a channel buffered with `SubBuffer`
   slots, records it under the topic, and returns it.
2. Implement `CountSubscribers`, returning the number of subscribers on a topic —
   `0` for a topic nobody subscribed to, **without** creating that topic.
3. Implement `TotalSubscribers`, the sum across every topic.
4. Implement `Topics`, the alphabetically sorted list of topics that have at
   least one subscriber.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Subscribe("orders"); Subscribe("orders"); Subscribe("shipping")
Output: CountSubscribers("orders") == 2, CountSubscribers("shipping") == 1
```

**Example 2:**

```
Input:  the broker above, then TotalSubscribers()
Output: 3      // subscriptions, not distinct topics
```

**Example 3:**

```
Input:  Subscribe("shipping"); Subscribe("audit"); Subscribe("orders"); Topics()
Output: ["audit", "orders", "shipping"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pub/sub pattern** | The broker's routing table is ordinary data; introspection is just reading it. |
| 2 | **Reading a missing key** | `b.subs[topic]` on an absent key yields a nil slice — a read never inserts, so counting cannot create a topic. |
| 3 | **len of a nil slice** | `len(nil slice)` is `0`, which is already the right answer for an unknown topic. |
| 4 | **Ranging a map** | Map iteration order is randomised on purpose, so any listing you hand out has to be sorted. |
| 5 | **maps and slices packages** | `slices.Sorted(maps.Keys(m))` is the modern one-liner for a sorted key list. |
| 6 | **Empty vs nil results** | Returning an empty slice keeps `len(...) == 0` true for callers either way. |

## Hint

Three of the four functions never write to the map. The one that does is the only
one allowed to make a topic exist.

## Validate

```bash
make verify
```
