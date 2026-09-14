# Table Snapshot Reader

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

Reading a consistent table snapshot means merging two sources: the live reader, which streams rows still in the write-ahead log, and the archive reader, which streams rows already compacted to cold storage. Both must be drained completely; the merge order does not matter because the rows are sorted downstream.

Snapshots come back with exactly one live row in them, however large the write-ahead log is.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [snapshotreader.go](snapshotreader.go) so that:

1. Every row from both readers appears in the result.
2. Either reader may finish first without cutting the other short.
3. The merge returns once both readers are closed and drained.
4. Two empty readers return `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  live l1,l2  archive a1
Output: all three rows, in any order
```

**Example 2:**

```
Input:  live closed and empty, archive a1,a2
Output: [a1 a2]
```

**Example 3:**

```
Input:  both readers closed and empty
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Nil retires an arm permanently | Assigning `nil` says "this source is finished" — it is not a per-iteration flag. |
| 2 | Retire only on close | The comma-ok `!ok` branch is the only place that knows a reader is exhausted. |
| 3 | Symmetry between arms | The archive arm nils only on close; the live arm must behave the same way. |
| 4 | Silent truncation | Nothing hangs or panics — the snapshot is simply short, which is worse. |

## Hint

Compare the two arms line by line. The live arm does something after a successful read that the archive arm does not.

## Validate

```bash
make verify
```
