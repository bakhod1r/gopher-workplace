# CDN Upload Semaphore

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The asset pipeline uploads build artefacts to the CDN, which drops connections above a per-account cap. A buffered channel is used as a counting semaphore so the uploader stays under that cap while still using every slot it is allowed.

The code in [uploadsemaphore.go](uploadsemaphore.go) compiles, returns the right URLs in the right order, and is wrong: under load it opens far more connections than `limit`. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `UploadAssets` so that:

1. At most `limit` uploads run at the same time; a `limit` of zero or less means unlimited.
2. Each asset's URL is written to its own slot, so the order matches the input.
3. The slot is returned on every exit path, panic included.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
UploadAssets(["a" "b"], 1, upload) => ["cdn:a" "cdn:b"]
```

**Example 2:**

```
UploadAssets(["a"], 5, upload) => ["cdn:a"]
```

**Example 3:**

```
UploadAssets(nil, 2, upload) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Counting semaphore** | A send takes a slot and a receive returns one; the slot must be held *for the duration of the work*. |
| 2 | **Release with `defer`** | `defer func(){ <-sem }()` returns the slot on every exit path — success, error or panic. |
| 3 | **Acquire before `go`** | Taking the slot in the loop bounds live goroutines as well as live uploads. |
| 4 | **Why order still looks right** | Disjoint `out[i]` writes keep the output correct even when the limit is violated, so only a concurrency probe catches this. |

## Hint

Count the instructions between taking the slot and giving it back. How much work happens in between?

## Validate

```bash
make verify
go test -race ./...
```
