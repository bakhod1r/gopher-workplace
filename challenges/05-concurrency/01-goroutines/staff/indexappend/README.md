# Index Append

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The search index is rebuilt nightly: workers score documents in parallel and collect everything above the threshold into one slice. The rebuild finishes, the index ships, and support tickets arrive saying documents have vanished from search. The count is different every night, and a rebuild with one worker always fixes it.

The code in [indexappend.go](indexappend.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IndexDocuments` so that:

1. Every document above the threshold appears in the result exactly once.
2. It holds for a 200,000-document rebuild with 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
IndexDocuments([]string{"aa", "b"}, 1, 2, rank) => 1 match
```

**Example 2:**

```
IndexDocuments(nil, 4, 0, rank)                 => []
```

**Example 3:**

```
IndexDocuments(docs, 0, 0, rank)                => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`append` is a read-modify-write** | It reads the header, maybe reallocates, writes an element and writes the header back. Three shared-state operations, none of them atomic. |
| 2 | **Slice headers are shared, not the elements** | Two workers appending at the same length write the same slot and one entry disappears. |
| 3 | **Reallocation makes it worse** | When `cap` is exceeded, one worker's growth points the header at a new array and every element appended to the old one is lost. |
| 4 | **Collect, then join** | A per-worker slice needs no synchronisation at all; the caller concatenates them after `Wait`. |

## Hint

Two workers call `append` at the same instant on the same slice variable. What length does each of them read, and where does each write?

## Validate

```bash
make verify
go test -race ./...
```
