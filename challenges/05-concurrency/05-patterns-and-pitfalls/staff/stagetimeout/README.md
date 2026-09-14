# Stage Timeout

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

`perItem` is a per-item SLA: an item that takes longer than that is stuck and gets cancelled, whatever else the batch is doing. Batch sizes here range from three items to fifty thousand, so a budget spent across the *whole* batch would fail the large batches for no reason other than their size — and those are the ones that matter.

The caller's context still bounds everything on top of that.

The code in [stagetimeout.go](stagetimeout.go) compiles, returns one result per item and cancels stuck work. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Process` so that:

1. Items well inside their budget all succeed, however many of them there are.
2. An item that exceeds `perItem` fails with `context.DeadlineExceeded`.
3. A stuck item does not fail its neighbours.
4. The caller's cancellation still reaches the items.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
200 items × 1ms, perItem = 50ms  => every item succeeds
```

**Example 2:**

```
item 2 hangs, perItem = 20ms     => item 2 times out, the rest succeed
```

**Example 3:**

```
caller cancels                    => the items see context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A budget has a scope** | Per item and per batch are different contracts, and the code must say which. |
| 2 | **A context per unit of work** | Create it inside the loop, cancel it when that unit is done. |
| 3 | **`cancel` inside a loop** | `defer` in a loop accumulates until the function returns; call it per iteration. |
| 4 | **Size-dependent failures** | The bug is invisible on small batches and certain on large ones. |

## Hint

Two hundred items, one timeout. Which item is the fiftieth one measured against?

## Validate

```bash
make verify
go test -race ./...
```
