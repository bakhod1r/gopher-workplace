# Broadcast at the Speed of the Sum

**Level:** staff  
**Topic:** 06-design-patterns-in-go — pub/sub

## Context

Eight services subscribe to the same topic. Each handler does real work — a
write, an HTTP call — and takes about 50ms. A publish therefore takes 400ms, and
the request that triggered it waits for all of it.

Worse, while those 400ms pass, nothing else can touch the broker: a new
subscription, an unsubscribe, a `Count` from a health check, another publisher on
an unrelated topic — all queued behind user code that the broker chose to run
while holding its lock.

The eight handlers have nothing to do with each other.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[pubsubbroadcastbug.go](pubsubbroadcastbug.go). Find it and fix it.

Required behaviour of `Publish`:

- runs every subscriber's handler for the topic and returns how many ran;
- handlers run **concurrently** — a broadcast to 8 × 50ms handlers takes about
  50ms, not 400ms (the graded test allows 200ms);
- `Publish` still **waits** for every handler before returning;
- **no user code runs while the broker's lock is held** — `Subscribe`,
  `Unsubscribe` and `Count` must work while a handler is in flight;
- a closed broker delivers nothing and returns `ErrClosed`;
- concurrent publishers and a concurrent unsubscribe stay safe (`-race` clean).

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
8 subscribers, each handler sleeps 50ms; b.Publish("events", "x")
Output: 8, nil — in about 50ms
```

**Example 2:**

```
// while a handler is blocked:
b.Subscribe("other", h); b.Count("other")
Output: 1 — the broker is not frozen
```

**Example 3:**

```
b.Close(); b.Publish("events", "x")
Output: 0, ErrClosed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fan-out vs pipeline** | Independent consumers are a fan-out: the cost is the slowest one, not the sum. Serial delivery imposes an ordering nobody asked for. |
| 2 | **Never call user code under a lock** | The handler can block, take other locks, or call back into the broker. Any of those turns a lock hold into a stall or a deadlock. |
| 3 | **Snapshot, then act** | Copy the subscriber list under the lock, release it, and deliver outside. The copy is what makes concurrent mutation safe. |
| 4 | **`sync.WaitGroup`** | Turns "fan out" into "fan out and join", which is what keeps `Publish` synchronous for its caller. |
| 5 | **Lock hold time** | Contention is a function of hold time × frequency. Milliseconds of user code under a global lock dwarf everything else. |
| 6 | **Aliasing the subscriber slice** | Ranging the broker's own slice after unlocking races with `Unsubscribe`'s in-place shifts; clone it. |
| 7 | **Measuring the property** | Two assertions: elapsed time versus the sum, and "can another operation proceed while a handler runs". Correctness tests see neither. |

## Hint

Two separate things happen inside the same lock: reading the subscriber list, and
running the handlers. Only one of them needs it.

## Validate

```bash
make verify
```
