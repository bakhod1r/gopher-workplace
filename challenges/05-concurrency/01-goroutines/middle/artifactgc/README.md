# Artifact GC

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The artifact store keeps npm tarballs, container layers and Go modules past their retention window. A nightly collector lists the expired keys in each bucket and deletes them. Listing is one call per bucket; deleting is one call per key, and objects under legal hold refuse deletion — that must be reported, not retried in place.

## Task

Implement the exported function(s) in [artifactgc.go](artifactgc.go) so that:

1. Spawn one goroutine per bucket; call `list` exactly once inside it.
2. Spawn a nested goroutine per returned key, joined with an inner `sync.WaitGroup`.
3. Count successful deletes in an `atomic.Int64`.
4. Append `"bucket/key"` for failed deletes under a `sync.Mutex`, then sort after the outer `Wait`.
5. Return `0, []string{}` for no buckets; a bucket that lists nothing spawns no delete.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  CollectGarbage([]string{"npm"}, list, del)   // 2 expired keys
Output: 2, []
```

**Example 2:**

```
Input:  CollectGarbage([]string{"docker"}, list, del)   // one key is on legal hold
Output: 1, [docker/locked]
```

**Example 3:**

```
Input:  CollectGarbage(nil, list, del)
Output: 0, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Work discovered at runtime** | The inner fan-out width is not known until `list` returns inside the goroutine. |
| 2 | **Nested goroutine trees** | `inner.Wait()` before the bucket goroutine returns, so the outer `Done` covers the deletes. |
| 3 | **Atomic vs mutex** | A counter wants an atomic; a growing slice wants a mutex. Both appear here, for different reasons. |
| 4 | **Fail-slow sweeps** | A locked object must not stop the other deletions or the other buckets. |

## Hint

`for _, key := range list(bucket)` evaluates `list` once, before the loop begins — which is exactly the "list once per bucket" the test asserts.

## Validate

```bash
make verify
```
