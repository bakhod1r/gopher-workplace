# Upload Validation Scan

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

A large upload is validated by a background scanner that reports the first rejected row. The caller only needs that first answer, so the scanner is given a cancel channel to watch: once the answer is delivered, the scan should stop and the goroutine should retire.

Each upload leaves a goroutine behind, and a busy import batch slowly exhausts the box.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [streamcancel.go](streamcancel.go) so that:

1. The first rejected row is returned with `true`.
2. An upload with no rejected rows returns `"", false`.
3. The scanning goroutine is cancelled before the function returns.
4. Repeated scans do not accumulate goroutines.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  rows ok1,bad1,bad2
Output: "bad1", true — and the scan stops
```

**Example 2:**

```
Input:  rows ok1,ok2
Output: "", false
```

**Example 3:**

```
Input:  no rows
Output: "", false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Cancellation must be signalled | A `case <-cancel` arm is inert until somebody closes `cancel`. |
| 2 | Early return ≠ cleanup | The caller has its answer, but the goroutine it started is still parked on an unbuffered send. |
| 3 | Close as broadcast | One close releases the scanner whatever it is waiting on, with no counting. |
| 4 | Leaks are invisible locally | Results stay correct; only goroutine and memory growth reveal the bug. |

## Hint

The scanner is written to be cancellable. Find the line that would actually cancel it.

## Validate

```bash
make verify
```
