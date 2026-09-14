# Ordered Page Renderer

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The report renderer builds pages across a pool of workers and streams them to a consumer that writes them straight into a PDF. Rendering may happen in any order — that is the whole point of the pool — but **delivery may not**: page 7 has to arrive after page 6, or the document is scrambled.

Workers sending their results directly to the output channel is the natural shape for a worker pool, and it is precisely what destroys the ordering. Whichever worker finishes first sends first, and since pages take wildly different amounts of time to render, "first finished" has nothing to do with "first page".

The code in [pageorder.go](pageorder.go) compiles, renders every page exactly once, uses a fixed pool, and closes its output correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Render` so that:

1. Pages are emitted to `out` in **input order**: index 0, 1, 2, …
2. Every page is rendered exactly once, with its `Index` set.
3. Rendering still happens **in parallel** — serialising the work is not a fix.
4. 100,000 pages render through a pool of 8 with a **goroutine count bounded by the pool** (`runtime.NumGoroutine()`).
5. `out` is closed exactly once, after the last page.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Render(pages, render, out, 4) => pages 0,1,2,… in order, then out closes
```

**Example 2:**

```
uneven render times, 8 workers => still strictly in order
```

**Example 3:**

```
Render(nil, render, out, 4) => out is closed with nothing sent
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Channels order per sender, not globally** | A channel preserves the order of one sender's sends; with N senders, arrival order is scheduling order. |
| 2 | **Separate completion from delivery** | Work may finish in any order as long as results are *emitted* in a defined one. |
| 3 | **Index-addressed results** | Writing to distinct slice elements from different goroutines is race-free and needs no lock. |
| 4 | **Fixed worker pool** | Goroutines track the pool size, never the number of jobs. |
| 5 | **Parallelism must still help** | Ordering the output must not serialise the rendering. |

## Hint

Ask which goroutine performs the send that reaches the consumer, and what decides the order of those sends when several workers finish at once. Then ask where a result could wait until its turn comes.

## Validate

```bash
make verify
go test -race ./...
```
