# Receipt Archiver

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The receipt archiver moves settled receipts into cold storage overnight. Some receipts are already archived and come back as errors — an ordinary, expected outcome of every run.

The code in [receiptarchiver.go](receiptarchiver.go) compiles, reads plausibly, and is wrong: one failing receipt and the call never comes back. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ArchiveReceipts` so that:

1. Every receipt runs on its own goroutine; the count of successes and the first error are returned.
2. `Done` must be reached on **every** exit path of the goroutine, including the error path.
3. The shared counter and error stay under the mutex.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ArchiveReceipts([]string{"a", "b"}, ok)   => 2, nil
```

**Example 2:**

```
ArchiveReceipts([]string{"a", "bad"}, f)  => 1, errFailed
```

**Example 3:**

```
ArchiveReceipts(nil, ok)                  => 0, nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer wg.Done()`** | The only placement that survives early returns and panics is a `defer` on the goroutine's first line. |
| 2 | **Early return inside a goroutine** | An error branch that returns skips every statement below it — including the counter decrement. |
| 3 | **Mutex-guarded shared state** | `done` and `firstErr` are touched by every goroutine, so both live under the same lock. |
| 4 | **Deadlock symptom** | A `Wait` that never returns is a missing `Done`, not a slow worker. |

## Hint

Follow the error branch line by line to the closing brace and list what it skipped.

## Validate

```bash
make verify
go test -race ./...
```
