# Event Feed Merge

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The event router merges a primary feed and a backup feed into one stream. In production the primary is usually the quiet one — it goes silent minutes before the backup finishes replaying — so the merge has to keep serving whichever feed is still producing.

The code in [mergedropstail.go](mergedropstail.go) compiles and passes every balanced test, and in production it drops most of the backup feed. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `MergeFeeds` so that:

1. Every event from both feeds appears in the result, sorted.
2. One feed closing only removes that feed from the merge; the other keeps draining.
3. The loop still terminates once both feeds are closed.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
MergeFeeds(["p1"], ["b1" "b2"], render) => ["e:b1" "e:b2" "e:p1"]
```

**Example 2:**

```
MergeFeeds(nil, ["b1"], render) => ["e:b1"]
```

**Example 3:**

```
MergeFeeds(nil, nil, render) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`v, ok := <-ch`** | `ok == false` means *this* channel is done — it says nothing about any other channel. |
| 2 | **Nil channel in `select`** | Assigning `nil` disables that arm forever, which is how you retire a finished source. |
| 3 | **A closed channel is always ready** | Leaving it in the `select` makes the loop spin on it; retiring it is not optional. |
| 4 | **Asymmetric feeds** | Equal-length test data hides every bug in a merge; make one source much longer. |

## Hint

Compare the two `select` arms. They handle the same event differently.

## Validate

```bash
make verify
go test -race ./...
```
