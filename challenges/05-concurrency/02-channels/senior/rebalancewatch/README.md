# Partition Rebalance Watch

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Each consumer-group member watches the coordinator for partition assignments. A revoke notice ends this member's generation: the watch stops there, and the member's processing loop — which ranges over the assignment channel — is expected to retire and rejoin.

Members that get revoked never rejoin; their processing goroutine simply stops responding.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [rebalancewatch.go](rebalancewatch.go) so that:

1. Assignments before the revoke are streamed, in order.
2. The revoke notice itself and anything after it are not streamed.
3. The channel is closed on every exit path — revoke or end of notices.
4. Consumers can always range to completion.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  notices p1,p2 (no revoke)
Output: p1 p2, then closed
```

**Example 2:**

```
Input:  notices p1,revoke,p2
Output: p1, then closed
```

**Example 3:**

```
Input:  no notices
Output: an immediately closed channel
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Every path owes a close | The producer's contract is "I will close when I stop sending" — an early `return` is stopping. |
| 2 | `defer` would cover both | One `defer close(out)` at the top of the goroutine makes the guarantee structural rather than repeated. |
| 3 | Missing close is a hang | No panic, no error: the consumer's `range` just waits on a channel whose sender is gone. |
| 4 | Bounded waits in tests | A hang is asserted with a `select` on a timer, never by letting the suite time out. |

## Hint

Two ways out of that goroutine. Count how many of them close the channel.

## Validate

```bash
make verify
```
