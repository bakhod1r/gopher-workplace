# CSV Import Worker Pool

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

A bulk import streams rows off an uploaded CSV. Parsing and validating a row costs real CPU, so a pool of workers reads directly from the row stream. Rows that fail validation are counted for the import report; the accepted record IDs are shown sorted so the report is stable between runs.

## Task

Implement the stubbed function in [csvimporter.go](csvimporter.go) so that:

1. `workers` goroutines consume the same `rows` channel; each row is parsed exactly once.
2. Accepted IDs come back sorted ascending, whatever order the workers finished in.
3. Rejected rows are counted, not collected.
4. `workers` of zero or less means one; an empty stream returns `nil, 0`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  rows a,b,c workers 2, all parse
Output: [A B C], 0
```

**Example 2:**

```
Input:  rows a,bad workers 2, "bad" fails validation
Output: [A], 1
```

**Example 3:**

```
Input:  rows (none) workers 4
Output: nil, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Many receivers, one channel | Each value goes to exactly one receiver, so N workers `range`ing one channel *is* the work distribution. |
| 2 | Close ends every worker | One `close` upstream ends all N `range` loops — that is the whole shutdown protocol. |
| 3 | Fan-in closer | `wg.Wait()` then `close(outcomes)` in its own goroutine, because no single worker may close a shared output. |
| 4 | Deterministic reporting | Concurrency scrambles completion order; sorting at the end is what makes the output reproducible. |

## Hint

Workers `range rows` and send an `{id, ok}` outcome. A closer goroutine waits and closes. The caller `range`s the outcomes, splitting into `imported` and a `rejected` counter, then sorts.

## Validate

```bash
make verify
```
