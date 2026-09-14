# Every Record In The Batch Is The Last One

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A batch encoder reuses one scratch buffer so it does not allocate per record — and every record in the returned batch reads as the final id, repeated. Encoding one record at a time and using it immediately works perfectly. The moment the results are collected, they turn out to have been the same bytes all along.

## Task

Fix the single planted bug in [byteslicereusebug.go](byteslicereusebug.go):

1. Find and fix the one bug so each returned record is independent.
2. The scratch buffer must still be reused for the rendering work — do not allocate a fresh scratch per id.
3. Allocations must stay proportional to the number of records, around one each.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Encode([1 2 3])
Output: ["id-1" "id-2" "id-3"]
```

**Example 2:**

```
Input:  Encode([7])
Output: ["id-7"]
```

**Example 3:**

```
Input:  Encode(nil)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reuse and retain are opposites** | A buffer can be recycled, or handed out, but not both for the same bytes. |
| 2 | **`scratch[:0]` does not detach** | Resetting the length leaves every previously handed-out slice pointing at the same array. |
| 3 | **The cost that remains** | One small copy per record, against one buffer growth per record — the scratch still earns its keep. |

## Hint

All the collected records point at the same backing array.

## Validate

```bash
make verify
```
