# Compliance Audit Shipper

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

Every privileged action writes an audit event, and the compliance sink bills per request, so events are shipped in batches. Batching sits between the event stream and a small pool of shippers. The classic production bug lives at the end of the stream: the buffer holds three events, the batch size is eight, the process shuts down, and those three audit records are gone — which is precisely the evidence an auditor asks for.

## Task

Implement the stubbed function in [auditshipper.go](auditshipper.go) so that:

1. Fill a buffer to `size` events and emit it as an `AuditBatch` with an increasing `Seq` from zero (a `size` below 1 means 1).
2. Flush whatever is left over as a final, short batch — never drop the tail.
3. Ship the batches with `workers` goroutines (a count below 1 means 1).
4. Return the receipts ordered by batch sequence.
5. Closing `done` stops the batcher and the pool; return an empty (non-nil) slice when nothing is shipped.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ShipAuditLog(open done, ["a" "b" "c"], 2, 2, ship)
Output: ["0:a+b" "1:c"]
```

**Example 2:**

```
Input:  ShipAuditLog(open done, ["a"], 5, 2, ship)
Output: ["0:a"]
```

**Example 3:**

```
Input:  ShipAuditLog(closed done, ["a" "b"], 2, 2, ship)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Batching stage | Accumulate into a buffer, emit when full, and **always** flush the remainder after the loop. |
| 2 | Sequence numbers | Tagging the batch with `Seq` is what lets an unordered pool produce an ordered report. |
| 3 | Copying the buffer | Emitting the same backing array twice aliases it; allocate a fresh slice per batch. |
| 4 | Stage into pool | One batcher goroutine feeding N shippers; `close` on the batch channel ends the pool. |
| 5 | Non-blocking pre-check | A `select` with `default` reads `done` before offering the batch, so an already-closed signal wins deterministically. |

## Hint

Compute the batch count up front — `(len(events)+size-1)/size` — so the receipt slice can be indexed by `Seq` without any locking.

## Validate

```bash
make verify
```
