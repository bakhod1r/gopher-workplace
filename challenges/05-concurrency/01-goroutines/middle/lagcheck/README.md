# Lag Check

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

Before a failover, the coordinator has to name the replica that is furthest behind. Lag is spiky, so each replica is sampled several times and judged by its worst reading. Samples are independent queries, so the check fans out over replicas and, beneath each replica, over samples — and the answer must be identical on every run, because it decides which node gets taken out of rotation.

## Task

Implement the exported function(s) in [lagcheck.go](lagcheck.go) so that:

1. Return `"", 0` when there are no replicas or `samples <= 0` — before spawning anything.
2. Spawn one goroutine per replica, and inside it one goroutine per sample.
3. Sample `s` writes `readings[s]` of a slice private to that replica's goroutine; after the inner `Wait`, reduce it to a peak in `peaks[i]`.
4. After the outer `Wait`, pick the highest peak; on a tie pick the lexicographically smaller replica name.
5. Sample exactly `len(replicas) * samples` times.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  WorstReplica([]string{"eu-1", "us-1"}, 3, sample)   // 40 vs 900
Output: us-1, 900
```

**Example 2:**

```
Input:  WorstReplica([]string{"us-1", "eu-1"}, 2, sample)   // both 100
Output: eu-1, 100
```

**Example 3:**

```
Input:  WorstReplica([]string{"eu-1"}, 0, sample)
Output: "", 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Two-level reduce** | Reduce inside the subtree (max of samples), then across subtrees (max of peaks). |
| 2 | **Seeded reductions** | Start from element 0, not from zero, or negative readings lose to a value nobody measured. |
| 3 | **Deterministic tie-breaking** | The name comparison, not the scheduler, decides the failover target. |
| 4 | **Private scratch buffers** | `readings` is allocated inside the replica goroutine, so its samples need no lock. |

## Hint

Both reductions are ordinary sequential loops — the only concurrency is in gathering the numbers. Keeping it that way is what makes the result reproducible.

## Validate

```bash
make verify
```
