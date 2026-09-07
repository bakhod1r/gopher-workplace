# The Loop That Cancels Its Own Parent

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The log leader commits a write by walking its followers until a majority acknowledges. Each follower gets a short sub-deadline so one wedged node cannot eat the commit budget. In production, commits that need more than one follower now fail with `context.Canceled` even when every node is healthy.

The code in [quorumcommit.go](quorumcommit.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CommitQuorum` so that:

1. Each replica is called with a context carrying its own `perReplica` sub-deadline.
2. Releasing one replica's sub-deadline must not affect the following replicas.
3. The walk stops as soon as a majority (`len(replicas)/2 + 1`) has acknowledged.
4. An empty set returns `ErrNoReplicas`; an exhausted set without a majority returns `ErrQuorumLost`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  CommitQuorum(ctx, 3 healthy replicas, time.Second)
Output: 2, nil
```

_Explanation:_ the third is never asked once quorum is reached.

**Example 2:**

```
Input:  CommitQuorum(ctx, nil, time.Second)
Output: 0, ErrNoReplicas
```

**Example 3:**

```
Input:  CommitQuorum(ctx, 3 replicas with 2 down, time.Second)
Output: 1, ErrQuorumLost
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Assignment vs declaration** | `ctx, cancel = ...` overwrites the loop's parent; `replicaCtx, cancel := ...` does not. |
| 2 | **Per-iteration contexts** | A sub-deadline belongs to one iteration and must die with it, alone. |
| 3 | **Cancel propagates downwards** | Cancelling a context you have made the loop's parent kills every later iteration. |

## Hint

Look closely at which variable the second iteration derives its context *from*.

## Validate

```bash
make verify
go test -race ./...
```
