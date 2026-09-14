# Replica Write Quorum

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

A durable write goes to every replica at once. Each replica reports back on a shared, unbuffered acknowledgement channel, and the coordinator assembles the replies in replica order so the quorum can be audited afterwards.

The coordinator never returns.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [replicasync.go](replicasync.go) so that:

1. Every replica is written to, in parallel.
2. The replies are returned in replica order.
3. `ReplicateRecord` always returns.
4. An empty replica set returns `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  replicas r1,r2, write = ToUpper
Output: [R1 R2]
```

**Example 2:**

```
Input:  replicas r1
Output: [R1]
```

**Example 3:**

```
Input:  no replicas
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | The closer must not block the drain | `wg.Wait()` on the collecting goroutine waits for senders that are waiting for that same goroutine to receive. |
| 2 | Unbuffered send blocks | With no buffer, a replica's ack completes only when the coordinator receives it — which it has not started doing. |
| 3 | The standard fan-in shape | Senders, a `wg.Wait()`-then-`close` goroutine, and a `range` in the caller. All three must run concurrently. |
| 4 | Order without ordering | Index-tagged acks give ordered output from unordered completion. |

## Hint

The drain loop is below the wait. Which goroutine has to reach it for `wg.Wait()` to ever return?

## Validate

```bash
make verify
```
