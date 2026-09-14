# Ordered Map

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Pages are rendered concurrently — rendering is slow and each page is independent — but the consumer writes them straight into a PDF as they arrive and cannot reorder anything. Page 7 arriving before page 3 is a document with its pages shuffled.

So the ordering constraint is on the *output*, not on the work: render in parallel, emit in page order.

The code in [orderedmap.go](orderedmap.go) compiles, renders every page concurrently and closes the stream when the document is complete. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Stream` so that:

1. Pages are emitted in page order, whatever order they finish rendering in.
2. Every page is emitted exactly once and the stream closes at the end.
3. Rendering still happens concurrently, bounded by `workers`.
4. A 20_000-page document completes and leaves nothing running.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Stream(50 pages, 4, render)  => page-0, page-1, … page-49
```

**Example 2:**

```
pages 0..15 slow, the rest fast  => still page order
```

**Example 3:**

```
Stream(nil, 4, render)       => closes immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Completion order is arbitrary** | Whoever finishes first reaches a shared channel first; that is not your order. |
| 2 | **A slot per item** | Give each page its own one-place channel and read the slots in order. |
| 3 | **Ordering costs buffering** | A slow early page holds up emission — bounded by design, not by luck. |
| 4 | **Bound the workers separately** | Ordering and concurrency are two different mechanisms; keep both. |

## Hint

Eight workers all send to one channel. What decides which rendered page lands in the stream first?

## Validate

```bash
make verify
go test -race ./...
```
