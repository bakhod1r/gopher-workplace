# Cancel the Stragglers Once Quorum Is Reached

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

A durable write goes to every storage replica, but the durability policy only requires two acknowledgements out of three. Waiting for the third is pure latency: it holds a request open on the slowest node in the cluster, for an outcome that is already decided. Once quorum is in, the shared write context is cancelled and the stragglers stop; replication will bring them into line. The cancellation is not an error — it is the answer arriving early.

## Task

Implement the exported function(s) in [quorumwrite.go](quorumwrite.go) so that:

1. Return `(0, ctx.Err())` if the caller's context is already finished, and `(0, ErrQuorumUnreachable)` when `quorum` exceeds the number of replicas — in both cases without writing.
2. Derive `writeCtx, cancel := context.WithCancel(ctx)` with `defer cancel()`, and start one goroutine per replica, each passing `writeCtx` to `write`.
3. Send every result to a channel buffered for all replicas, so no goroutine can block on a result nobody reads.
4. Read results until the acknowledgements reach `quorum`: then `cancel()` and return `(acks, nil)`.
5. If every replica has reported and quorum was not reached, return `(acks, ErrNoQuorum)`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  WriteWithQuorum(live ctx, [eu-1, eu-2, eu-3], 2, write that acks)
Output: 2, nil   (the third replica is cancelled)
```

**Example 2:**

```
Input:  WriteWithQuorum(live ctx, [eu-1, eu-2, eu-3], 2, write failing on eu-2 and eu-3)
Output: 1, ErrNoQuorum   (all three reported first)
```

**Example 3:**

```
Input:  WriteWithQuorum(live ctx, [eu-1, eu-2], 3, write)
Output: 0, ErrQuorumUnreachable   (nothing written)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Buffered result channel** | A buffer the size of the fan-out means abandoned goroutines can still finish and exit instead of leaking on a blocked send. |
| 2 | **Cancelling on success** | `cancel()` is not only an error path: reaching the goal early is the most common reason to stop siblings. |
| 3 | **`defer cancel()` plus an early `cancel()`** | Calling `cancel` twice is safe and idempotent, so the defer stays as the catch-all. |

## Hint

The straggler's goroutine must be able to send its result after you have returned — that is what the buffer is for.

## Validate

```bash
make verify
```
