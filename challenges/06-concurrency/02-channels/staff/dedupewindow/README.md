# Dedupe Window

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The broker interleaves retries with new traffic, so a duplicate almost never arrives immediately after its original — it turns up a few messages later, behind whatever else was in flight. Suppressing only back-to-back repeats catches the one case that does not happen in production.

The window is finite so the stage's memory is bounded: an id older than `window` forwarded ids is forgotten, and a later copy of it is forwarded again.

The code in [dedupewindow.go](dedupewindow.go) compiles, forwards ids in order and closes its output. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Dedupe` so that:

1. Ids with no repeats pass through unchanged, in order.
2. A repeat within the last `window` forwarded ids is suppressed, adjacent or not.
3. An id that has fallen out of the window is forwarded again.
4. 200_000 ids stream through with bounded memory and no goroutine left behind.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
window 3, in: a b a c a   => a b c
```

**Example 2:**

```
window 2, in: a b c a     => a b c a
```

**Example 3:**

```
window 3, in: a a b       => a b
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Window vs last value** | Remembering one id is a window of size one, whatever the parameter says. |
| 2 | **Ring buffer + set** | The ring bounds the memory; the map makes the lookup O(1). |
| 3 | **Eviction is the bound** | What leaves the ring must leave the set, or the memory is unbounded again. |
| 4 | **Duplicates are normal traffic** | At-least-once delivery means retries interleave with everything else. |

## Hint

The stage remembers one id. What does the `window` parameter change about that?

## Validate

```bash
make verify
go test -race ./...
```
