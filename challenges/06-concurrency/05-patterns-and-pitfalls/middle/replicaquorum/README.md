# Replicated Write Quorum

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

A durable write goes to every replica in the set, but the client is only promised that a *quorum* accepted it. Waiting for the whole set would tie every write to the slowest disk in the cluster — one node in GC pause and p99 latency doubles. So the coordinator counts acknowledgements, returns the moment quorum is reached, and cancels the stragglers.

## Task

Implement the stubbed function in [replicaquorum.go](replicaquorum.go) so that:

1. Write to every replica concurrently.
2. Return as soon as `quorum` replicas acknowledge, cancelling the rest (a `quorum` below 1 means 1).
3. Return the acknowledging replica names sorted, exactly `quorum` of them.
4. Return `ErrQuorumNotReached` with a nil slice when too few replicas acknowledge — including an empty replica set or a quorum larger than the set.
5. Return `ctx.Err()` with a nil slice when the caller's context is already finished, and leave no goroutine running.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  WriteQuorum(live ctx, rec, ["ok-a" "ok-b" "slow-c"], 2, write)
Output: ["ok-a" "ok-b"], nil
```

**Example 2:**

```
Input:  WriteQuorum(live ctx, rec, ["ok-a" "dead-b"], 2, write)
Output: nil, ErrQuorumNotReached
```

**Example 3:**

```
Input:  WriteQuorum(cancelled ctx, rec, ["ok-a"], 1, write)
Output: nil, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Quorum as a counted race | Not "first wins" but "first N win"; the cancel fires when the counter hits the threshold. |
| 2 | Buffered ack channel | Capacity `len(replicas)` guarantees a late acknowledgement never blocks its goroutine. |
| 3 | Drain then decide | Ranging the ack channel to completion after `close` is what lets the collector count without a lock. |
| 4 | Cancel is not failure | A straggler's `context.Canceled` is an expected outcome, not an error to report. |

## Hint

`go func(){ wg.Wait(); close(acks) }()`, then `for r := range acks { … }` on the caller's goroutine, calling `cancel()` as soon as you have collected `quorum` names.

## Validate

```bash
make verify
```
