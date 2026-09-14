# Image Resize Slot Pool

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The thumbnail service renders images using a fixed number of slots, because the renderer is memory-hungry and the box has a hard ceiling. A slot is a token taken from a pool channel and returned when the work is done. The pool's buffer has headroom so operators can add slots at run time without restarting.

The code in [slotdoublerelease.go](slotdoublerelease.go) compiles, returns the right results, and lets the renderer exceed its slot limit after a few rejected images. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ResizeImages` so that:

1. At most `limit` renders run at once, however many images are rejected.
2. Every borrowed slot is returned exactly once.
3. Results stay in input order and the rejection count is unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ResizeImages(["a" "b"], 2, resize) => ["sm:a" "sm:b"], 0
```

**Example 2:**

```
ResizeImages(["a" "bad-b" "c"], 2, resize) => ["sm:a" "" "sm:c"], 1
```

**Example 3:**

```
ResizeImages(nil, 2, resize) => [], 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Exactly-once release** | A token pool is only a limit if every borrow is matched by *one* return. |
| 2 | **`defer` already covers it** | Once the release is deferred, an explicit release on any path is a duplicate. |
| 3 | **Buffer headroom hides it** | With a tight buffer the double return would block; with headroom it silently raises the limit. |
| 4 | **Growth by failure** | Each rejection permanently enlarges the pool, so the ceiling drifts up under load. |

## Hint

Count how many times a rejected image gives its slot back.

## Validate

```bash
make verify
go test -race ./...
```
