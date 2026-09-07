# Audit Record Shipper

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The audit collector hands the shipper a page of records terminated by an end-of-stream sentinel. Everything before the sentinel belongs to this shipment and goes to the sink; anything after it belongs to the next page and must be left alone. The shipper owns the sink and closes it when the shipment ends.

Any page with records after the sentinel takes the shipper down.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [auditbroadcast.go](auditbroadcast.go) so that:

1. Records before the first sentinel are sent, in order.
2. The sentinel itself and everything after it are not sent.
3. The sink is closed exactly once, whether or not a sentinel appears.
4. `ShipRecords` never panics.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  records r1,r2
Output: sink holds r1,r2 and is closed
```

**Example 2:**

```
Input:  records r1,<eos>,r2
Output: sink holds r1 and is closed
```

**Example 3:**

```
Input:  records <eos>
Output: sink is empty and closed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Close ends the loop's *right* | Closing while still iterating leaves the loop free to attempt another send — which panics. |
| 2 | `break` vs. `continue` | `continue` keeps the loop alive; `break` leaves it and lets the single close after the loop run. |
| 3 | One close per channel | The trailing `close(sink)` already covers every exit; a second close inside the loop is both a panic risk and a double close. |
| 4 | Sentinel handling | Stopping *at* a marker is a loop-control decision, not a channel-lifecycle one. |

## Hint

After the sentinel branch runs, where does control go next — and what happens on the following record?

## Validate

```bash
make verify
```
