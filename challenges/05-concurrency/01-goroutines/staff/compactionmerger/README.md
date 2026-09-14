# Compaction Merger

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Compaction merges many on-disk segments into one output block, and the block becomes the new source of truth for the table. Each worker claims a slot in the output for every record it emits. There is a mutex around the cursor, the record count is always right, and yet after a big compaction the table has holes — records that existed yesterday and do not exist today.

The code in [compactionmerger.go](compactionmerger.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `MergeSegments` so that:

1. Every record from every segment appears in the output block exactly once.
2. It holds for 16 segments of 5,000 records merged by 16 workers — the graded constraint.
3. `go test -race` reports no data race, and no slot is left empty.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
MergeSegments([][]string{{"a"}, {"b"}}, 2) => 2 records
```

**Example 2:**

```
MergeSegments(nil, 4)                      => [], 0
```

**Example 3:**

```
MergeSegments(segments, 0)                 => [], 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The claim and the read are one operation** | Reading the cursor and advancing it must happen inside the same critical section, or two workers claim the same slot. |
| 2 | **A lock in the wrong place proves nothing** | The counter here is perfectly synchronised; it is the *use* of its value that is not. |
| 3 | **Overwrites are silent** | The record count stays exactly right while records are lost — only a set comparison catches it. |
| 4 | **Cheaper claims** | `atomic.AddInt64(&cursor, 1) - 1` claims a slot in one instruction; claiming a whole range per worker removes the contention entirely. |

## Hint

Two workers execute the slot-claiming lines at the same time. Write down the value each of them puts in `slot`.

## Validate

```bash
make verify
go test -race ./...
```
