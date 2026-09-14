# Upload Semaphore

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The backup uploader takes a `limit` because the object store throttles hard above a few parallel uploads. There is a buffered channel, there is an acquire, there is a release — and in production five thousand uploads still hit the store at once and the whole batch comes back 503.

The code in [uploadsemaphore.go](uploadsemaphore.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `UploadAll` so that:

1. At most `limit` uploads are in flight at any instant — the graded constraint, measured from inside the uploader over 5,000 files.
2. Every permit taken is returned, on every path, so the run cannot deadlock.
3. The byte total is unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
UploadAll([]string{"a", "bb"}, 2, size) => 3
```

**Example 2:**

```
UploadAll(nil, 4, size)                 => 0
```

**Example 3:**

```
UploadAll([]string{"a"}, 0, size)       => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Channel as a counting semaphore** | The buffer size is the limit; a send acquires a permit and a receive returns one. |
| 2 | **A permit must span the guarded work** | Releasing before the work leaves the critical region empty — the limit is enforced over nothing. |
| 3 | **`defer` for release** | The release has to survive early returns and panics, or the pool bleeds permits and the run wedges. |
| 4 | **Measuring concurrency, not timing** | Peak in-flight count is an observation; "it seemed slower" is not. |

## Hint

Between the acquire and the release, what work is actually protected?

## Validate

```bash
make verify
go test -race ./...
```
