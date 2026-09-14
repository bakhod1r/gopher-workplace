# Log Ingest Pipeline

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The ingest service reads raw log lines, parses and filters them, and writes the survivors to the search index. It is a three-stage pipeline: one goroutine reads, one parses, and the caller's goroutine indexes.

The code in [ingestpipeline.go](ingestpipeline.go) compiles, reads plausibly, and is wrong: the call never comes back. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IngestLines` so that:

1. Every stage terminates once its input is exhausted.
2. The index IDs come back in input order.
3. Lines that `parse` rejects contribute nothing.
4. An empty input returns an empty, non-nil slice.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
IngestLines(["err disk" "info ok"], parse, index) => ["idx:disk"]
```

**Example 2:**

```
IngestLines(["info ok"], parse, index) => []
```

**Example 3:**

```
IngestLines(nil, parse, index) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Close propagation** | A pipeline terminates because each stage closes its output when its input is drained — the signal travels downstream. |
| 2 | **Channel ownership** | The goroutine that writes a channel is the one that must close it; nobody else can know when it is finished. |
| 3 | **`for range` over a channel** | It ends *only* on close. An open, empty channel blocks forever. |
| 4 | **`defer close`** | Placing the close in a `defer` covers the early-return paths a plain trailing `close` misses. |

## Hint

Both other stages announce that they are finished. Which one stays silent?

## Validate

```bash
make verify
go test -race ./...
```
