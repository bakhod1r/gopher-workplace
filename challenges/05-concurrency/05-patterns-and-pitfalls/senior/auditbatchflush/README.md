# Audit Batch Flush

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Every privileged action writes an audit event, and the compliance sink bills per request, so a batching stage groups events before a small pool of shippers sends them. Auditors ask for exactly the records that are missing, so a batcher that loses events is a compliance incident, not a performance bug.

The code in [auditbatchflush.go](auditbatchflush.go) compiles, ships full batches perfectly, and loses events. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ShipAuditEvents` so that:

1. Events are grouped into batches of at most `size`, tagged with an increasing sequence from zero.
2. Whatever remains in the buffer at the end of the stream is shipped as a final, short batch.
3. The receipts come back ordered by batch sequence.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ShipAuditEvents(["a" "b" "c"], 2, 2, ship) => ["0:a+b" "1:c"]
```

**Example 2:**

```
ShipAuditEvents(["a"], 5, 2, ship) => ["0:a"]
```

**Example 3:**

```
ShipAuditEvents(nil, 2, 2, ship) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Batching stage** | The loop emits full batches; the code *after* the loop emits the partial one. Both are required. |
| 2 | **Off-by-a-batch** | Any input that is not an exact multiple of `size` loses up to `size-1` items. |
| 3 | **Fresh buffer per batch** | `append` reuses the backing array, so each emitted batch needs its own slice. |
| 4 | **Sequence numbers** | Tagging each batch is what lets an unordered pool produce an ordered receipt list. |

## Hint

Run the loop in your head with three events and a size of two. What is in `buf` when it ends?

## Validate

```bash
make verify
go test -race ./...
```
