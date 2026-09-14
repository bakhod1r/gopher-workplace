# Bitrate Probe

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

Before the player commits to a rendition, the packager probes every variant in the manifest and pins the highest-bitrate one. Probing a variant means pulling a segment, so all variants are probed at once — but two variants can measure identically, and the same manifest must always pin the same variant or the CDN cache key changes on every run.

## Task

Implement the exported function(s) in [bitrateprobe.go](bitrateprobe.go) so that:

1. Return `""` immediately for an empty variant list — no goroutines.
2. Measure each variant in its own goroutine, writing into `rates[i]` of a pre-sized slice.
3. Join with a `sync.WaitGroup` before reading any measurement.
4. Reduce sequentially after `Wait`: highest rate wins; on a tie the lexicographically smaller name wins.
5. Measure each variant exactly once.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  BestVariant([]string{"720p", "1080p", "480p"}, measure)  // 2500 / 6000 / 900
Output: 1080p
```

**Example 2:**

```
Input:  BestVariant([]string{"720p", "1080p"}, measure)  // both 4000
Output: 1080p
```

**Example 3:**

```
Input:  BestVariant(nil, measure)
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fan-out then reduce** | Do the parallel part in goroutines, the comparison sequentially — a concurrent max needs a lock and still gives a non-deterministic tie. |
| 2 | **Per-index result slots** | Slot `i` is owned by goroutine `i`, so no synchronisation beyond the `WaitGroup` is needed. |
| 3 | **Deterministic tie-breaking** | "Whoever finished first" is not a rule; the name comparison is. |
| 4 | **Happens-before via `Wait`** | `wg.Wait()` is what makes the writes visible to the reducing loop. |

## Hint

Reducing inside the goroutines with a mutex looks fine and still breaks: the winner then depends on which goroutine reached the lock first. Keep the comparison in one place, after `Wait`.

## Validate

```bash
make verify
```
