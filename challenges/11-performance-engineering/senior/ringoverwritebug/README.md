# The Window That Will Not Slide

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

The last-N-latencies ring is the cheapest telemetry in the service: fixed memory, no allocation, no lock. Once it fills, though, the reported window stops moving — the newest sample keeps landing in the same slot and the two behind it are frozen at whatever they were when the ring first filled.

## Task

Fix the single planted bug in [ringoverwritebug.go](ringoverwritebug.go):

1. Find and fix the one bug so a full ring drops the oldest sample and keeps the newest `n`.
2. `Len` must stay at the capacity once full, and `Slice` must return oldest-first order.
3. A ring of capacity 1 must report only the last pushed sample.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(3); Push(1..5); Slice()
Output: [3 4 5]
```

**Example 2:**

```
Input:  New(1); Push(1); Push(2); Slice()
Output: [2]
```

**Example 3:**

```
Input:  New(3); Push(1..5); Sum()
Output: 12
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`start` is the oldest slot** | Overwriting it is only half the job; it must then point at the new oldest. |
| 2 | **Modular arithmetic wraps the index** | `(start+1) % len(buf)` is the whole advance, no branch needed. |
| 3 | **Full and not-full are different paths** | Below capacity `count` grows; at capacity `start` moves and `count` holds. |

## Hint

When the ring is full the oldest slot is overwritten — but `start` still names it.

## Validate

```bash
make verify
```
