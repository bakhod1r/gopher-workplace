# Thumbnail Farm

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

The media pipeline renders every uploaded asset into a set of display sizes. Assets are independent, and so are the sizes inside one asset, so the farm fans out twice: a goroutine per asset, and a goroutine per size beneath it. Billing needs the exact byte total, and the retry queue needs the failures in a stable order.

## Task

Implement the exported function(s) in [thumbnailfarm.go](thumbnailfarm.go) so that:

1. Spawn one goroutine per asset, and inside each of those one goroutine per size.
2. Join the inner tree with its own `sync.WaitGroup` before the outer goroutine returns.
3. Add successful byte counts into an `atomic.Int64` — many goroutines increment it.
4. Record failures as `"asset@size"` under a mutex, then sort them.
5. Return `0, []string{}` when there is nothing to render.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  GenerateThumbnails([]string{"hero.png"}, []int{100, 200}, render)
Output: 300, []
```

**Example 2:**

```
Input:  GenerateThumbnails([]string{"a.png", "corrupt.png"}, []int{10, 20}, render)
Output: 30, [corrupt.png@10 corrupt.png@20]
```

**Example 3:**

```
Input:  GenerateThumbnails(nil, []int{100}, render)
Output: 0, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nested goroutine trees** | Each level needs its own `WaitGroup`; the outer `Done` must fire after the inner `Wait`. |
| 2 | **`atomic.Int64` counters** | A pure counter needs no mutex — `Add` is the whole critical section. |
| 3 | **Loop variable capture** | Pass `asset` and `size` in as parameters so each goroutine sees its own value. |
| 4 | **Sorting for determinism** | Two levels of goroutines means completion order is doubly arbitrary. |

## Hint

The outer goroutine's `defer wg.Done()` runs after its body returns — so calling `inner.Wait()` at the end of the body is enough to make the outer group cover the whole subtree.

## Validate

```bash
make verify
```
