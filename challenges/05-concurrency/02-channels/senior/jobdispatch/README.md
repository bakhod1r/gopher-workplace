# Render Job Dispatcher

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

The render farm's dispatcher pushes jobs onto a queue that a worker pool drains, and streams finished artefact names back to the caller. Callers range over the returned channel, so the dispatcher is responsible for ending that stream when the batch is complete.

Every caller currently hangs after the last result.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [jobdispatch.go](jobdispatch.go) so that:

1. Every job produces exactly one result.
2. Ranging over the returned channel terminates once the batch is done.
3. An empty job list yields an immediately closed channel.
4. At most `workers` renders run at once; `workers` of zero or less means one.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  jobs j1,j2 workers 2, render = ToUpper
Output: J1 and J2, then the channel closes
```

**Example 2:**

```
Input:  jobs j1 workers 5
Output: J1, then the channel closes
```

**Example 3:**

```
Input:  no jobs, workers 3
Output: an immediately closed channel
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Two channels, two closes | `queue` and `results` each need an owner; closing one says nothing about the other. |
| 2 | `wg.Wait()` is not a close | Waiting proves the senders are done; the consumer only learns that from `close`. |
| 3 | Where the closer belongs | Right after `wg.Wait()`, on the goroutine that already knows every worker has finished. |
| 4 | Bounded waits in tests | A missing close shows up as a hang; a test asserts it with a `select` on a timer rather than by hanging. |

## Hint

The dispatcher goroutine closes `queue` and then waits. What has it still not told the consumer?

## Validate

```bash
make verify
```
