# Closing a Channel the Producers Still Hold

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Document scoring is fanned out over a worker pool and streamed back on a channel the caller ranges over. The closer goroutine is there, the wait group is there, and small result sets come back perfectly. Ranking a real corpus panics the service with `send on closed channel`.

The code in [fanoutclose.go](fanoutclose.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ScoreDocuments` so that:

1. Every document is scored exactly once and streamed to the caller.
2. The result channel is closed only after every worker has finished sending.
3. The caller's `range` terminates.
4. One hundred thousand documents across eight workers produce an exact checksum.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ScoreDocuments(1_000, 8, score)
Output: 1_000 scores, then the channel closes
```

**Example 2:**

```
Input:  ScoreDocuments(0, 8, score)
Output: no scores, channel closed immediately
```

**Example 3:**

```
Input:  ScoreDocuments(100_000, 8, score)
Output: an exact checksum over every document
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Who closes a channel** | The producers do, once, after the last send — never a third party mid-flight. |
| 2 | **`go wg.Wait()`** | Spawning the wait *is not* waiting: control falls straight through to the next line. |
| 3 | **Send on closed channel** | A panic, not a dropped value — and it happens in a worker, taking the process with it. |

## Hint

Read the two statements before the return as the scheduler sees them. What has the calling goroutine actually waited for?

## Validate

```bash
make verify
go test -race ./...
```
