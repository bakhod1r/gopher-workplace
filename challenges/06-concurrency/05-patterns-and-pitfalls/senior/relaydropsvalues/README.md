# Audit Relay Stage

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The ingest pipeline tags every event and relays it to the audit sink. The sink is the system of record: dropping an event is a compliance problem, and the correct response to a slow sink is back pressure — the relay should wait.

The code in [relaydropsvalues.go](relaydropsvalues.go) compiles, keeps ordering, never blocks, and quietly loses most of a real stream. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RelayEvents` so that:

1. Every source event reaches the sink, tagged, in stream order.
2. A busy sink applies back pressure to the relay rather than causing loss.
3. An empty input returns an empty non-nil slice, and the pipeline still terminates.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RelayEvents(["a" "b"], tag) => ["t:a" "t:b"]
```

**Example 2:**

```
RelayEvents(["a"], tag) => ["t:a"]
```

**Example 3:**

```
RelayEvents(nil, tag) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`default` in a `select`** | It turns a channel operation into "try once" — on an unbounded channel that means "drop unless a receiver is parked right now". |
| 2 | **Back pressure** | A blocking send is a feature: it slows the producer to the consumer's rate instead of discarding data. |
| 3 | **Lossy by construction** | The loss is not a race that sometimes happens; it is the documented behaviour of the code as written. |
| 4 | **When dropping is right** | Metrics samples, yes. An audit stream, never — and the code must say which one it is. |

## Hint

What happens to `tag(e)` when the sink is between two iterations of its loop?

## Validate

```bash
make verify
go test -race ./...
```
