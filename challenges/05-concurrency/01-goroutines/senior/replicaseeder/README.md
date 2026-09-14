# Replica Seeder

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The replica seeder copies shard data to new replicas. The limit is the network budget the seeder is allowed to consume without starving live reads.

The code in [replicaseeder.go](replicaseeder.go) compiles, reads plausibly, and is wrong: the concurrency limit is configured, respected on paper, and ignored in practice. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SeedReplicas` so that:

1. Never run more than `limit` work functions at the same time; treat `limit < 1` as `1`.
2. The semaphore slot must be held **for the duration of the work**, not just touched.
3. Results keep input order, one slot per replica.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
SeedReplicas([]string{"a", "b"}, 1, ok)  => [<nil> <nil>]
```

**Example 2:**

```
SeedReplicas([]string{"bad"}, 4, f)      => [errFailed]
```

**Example 3:**

```
SeedReplicas(nil, 4, ok)                 => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Counting semaphore** | A buffered channel is a permit pool: a send acquires, a receive releases. |
| 2 | **Critical section** | The permit has to cover the expensive call; releasing first makes the pool decorative. |
| 3 | **`defer` for release** | `defer func() { <-sem }()` returns the permit however the goroutine exits. |
| 4 | **Bounded resources** | The limit is a real budget — connections, file handles, downstream quota — not a style preference. |

## Hint

Between the acquire and the release, ask what work is actually protected.

## Validate

```bash
make verify
go test -race ./...
```
