# Multipart Upload Limiter

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

Large objects are uploaded part by part to the object store. Firing every part at once trips the store's per-connection limit and shreds the retry budget, so the uploader keeps a fixed number of uploads open. Whatever the finishing order, the retry pass needs the failed parts back in part order.

## Task

Implement the stubbed function in [bulkupload.go](bulkupload.go) so that:

1. Every part is uploaded exactly once.
2. At most `inFlight` uploads run at any moment; `inFlight` of zero or less means one.
3. Failed parts come back in the original order of `parts`.
4. `nil` is returned when nothing failed or there was nothing to upload.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  parts p1,p2,p3 inFlight 2, p2 fails
Output: [p2]
```

**Example 2:**

```
Input:  parts p1 inFlight 9, all succeed
Output: nil
```

**Example 3:**

```
Input:  parts (none) inFlight 4
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Semaphore channel | A `chan struct{}` with capacity `inFlight`: acquire by sending, release by receiving. The buffer *is* the limit. |
| 2 | Acquire before spawning | Taking the slot in the loop, not inside the goroutine, bounds the goroutines too — not just the uploads. |
| 3 | `defer` release order | `defer wg.Done()` then `defer func(){ <-slots }()` run last-in-first-out; the slot frees before the wait group ticks. |
| 4 | Result ordering | Record outcomes per index and rebuild the failure list afterwards, instead of appending from goroutines. |

## Hint

`slots := make(chan struct{}, inFlight)`. Send into it *before* `go`, receive from it in a `defer` inside. Write `ok[i]` per goroutine, then walk `parts` once after `wg.Wait()`.

## Validate

```bash
make verify
```
