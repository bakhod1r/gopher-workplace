# The Tail Of Every Stream Disappears

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

Records are batched to cut the number of writes. Counting what arrives downstream shows a shortfall of up to one batch per stream — always the most recent records, always at the end. Streams whose record count happens to be a multiple of the batch size arrive complete, which is why the loss looked random.

## Task

Fix the single planted bug in [batchflushlostbug.go](batchflushlostbug.go):

1. Find and fix the one bug so `Close` delivers a partly filled final batch.
2. `Close` on a clean boundary must not write an empty batch.
3. `Close` must stay safe to call twice.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  size 3; Add a,b,c,d; Close
Output: [[a b c] [d]]
```

**Example 2:**

```
Input:  size 2; Add a,b; Close
Output: [[a b]]
```

**Example 3:**

```
Input:  size 4; Close
Output: no batches
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Close means flush** | Buffered writers hold data that only a close or an explicit flush releases. |
| 2 | **Discarding is not delivering** | Resetting the buffer makes the loss silent — no error, no partial write. |
| 3 | **The boundary case hides it** | Exact multiples flush on the last `Add`, so round-numbered tests never see the bug. |

## Hint

`Close` clears the buffer. It never gives it to anyone.

## Validate

```bash
make verify
```
