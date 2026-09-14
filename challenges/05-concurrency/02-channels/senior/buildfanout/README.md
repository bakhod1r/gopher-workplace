# Build Log Follower Stream

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

When someone opens a build's log page, the server streams the lines to that follower and stops as soon as the follower disconnects — which arrives as a closed `cancel` channel. The follower ranges over the stream, so it has to be closed on both the normal and the cancelled path.

Every cancelled stream panics.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [buildfanout.go](buildfanout.go) so that:

1. Log lines are streamed in order while the follower is connected.
2. A cancelled follower stops the stream promptly.
3. `out` is closed exactly once on every exit path.
4. `StreamBuildLog` never panics.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  lines l1,l2 with no cancellation
Output: out receives l1,l2 and is closed
```

**Example 2:**

```
Input:  lines l1,l2 with cancel already closed
Output: out is closed with nothing sent
```

**Example 3:**

```
Input:  no lines
Output: out is closed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `defer` covers every return | Once `defer close(out)` is registered, every `return` below it closes the channel — including this one. |
| 2 | Cancellation is a `select` arm | Racing the send against `<-cancel` is what makes a disconnect stop the stream mid-send. |
| 3 | One owner, one close | Two close sites on the same channel is a bug even when only one of them runs on most paths. |
| 4 | Deterministic arm selection | With no reader on an unbuffered `out` and `cancel` already closed, only one arm can be ready — which is what makes the failure reproducible. |

## Hint

The function's first line already promises something about `out`. What does the cancel branch promise on top of it?

## Validate

```bash
make verify
```
