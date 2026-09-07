# Snapshot Quorum

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

Before a restore, the backup verifier checks that every replica of a snapshot holds the same bytes. Reading a snapshot from a replica is a slow object-store round trip, so the verifier fans out over snapshots and, beneath each one, over replicas. A snapshot whose replicas disagree is torn and must be re-taken; the list is sorted because it drives an idempotent repair job.

## Task

Implement the exported function(s) in [snapshotquorum.go](snapshotquorum.go) so that:

1. Return `[]string{}` without reading anything when `replicas <= 0`.
2. Spawn one goroutine per snapshot, and inside it one goroutine per replica.
3. Have replica goroutine `r` write into `sums[r]` of a per-snapshot slice — a slice owned by that snapshot's goroutine alone.
4. After the inner `Wait`, compare every checksum against `sums[0]` and mark the snapshot in `bad[i]` if any differs.
5. Build the sorted result after the outer `Wait`, and read each snapshot exactly `replicas` times.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  DivergedSnapshots([]string{"snap-1", "snap-2"}, 3, read)   // all agree
Output: []
```

**Example 2:**

```
Input:  DivergedSnapshots([]string{"z-snap", "a-snap"}, 2, read)   // both torn
Output: [a-snap z-snap]
```

**Example 3:**

```
Input:  DivergedSnapshots([]string{"snap-1"}, 0, read)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Per-subtree private state** | `sums` is allocated inside the snapshot goroutine, so only its own children touch it. |
| 2 | **Nested goroutine trees** | Comparing before `inner.Wait()` compares empty strings. |
| 3 | **Quorum comparison** | "All equal" is `every element == sums[0]`, which is trivially true for one replica. |
| 4 | **Guard clauses** | `replicas <= 0` returns before any goroutine exists. |

## Hint

Allocating `sums` inside the outer goroutine rather than outside it is the whole trick — each snapshot gets a private scratch slice and no lock is ever needed.

## Validate

```bash
make verify
```
