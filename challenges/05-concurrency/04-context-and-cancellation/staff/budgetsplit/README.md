# Budget Split

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

`total` is the budget for the whole operation — this service's promise to its own caller — and retries are spent out of it. A hanging backend must cost one budget, not one budget per attempt: five attempts against a dead dependency is how a 100ms promise becomes a 500ms one, and how a queue of such requests turns a slow dependency into an outage.

The code in [budgetsplit.go](budgetsplit.go) compiles, retries correctly and honours the caller's cancellation. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Retry` so that:

1. A successful attempt ends the retries immediately.
2. Exhausted attempts report the last error.
3. Every attempt hanging costs about `total` in wall time, not `attempts × total`.
4. Successive attempts see deadlines that do not move outwards.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
attempt fails twice then succeeds  => nil after 3 attempts
```

**Example 2:**

```
total = 100ms, 5 hanging attempts  => returns after about 100ms
```

**Example 3:**

```
caller cancels during attempt 2    => context.Canceled, no attempt 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Deadline vs timeout** | A deadline is an absolute instant that survives the loop; a duration restarts every time it is used. |
| 2 | **Budgets are for operations** | The promise was made once, for the whole call — retries spend it, they do not renew it. |
| 3 | **`context.WithDeadline`** | Fix the instant once, then derive every attempt from it. |
| 4 | **Retry amplification** | Per-attempt budgets multiply the load a failing dependency receives. |

## Hint

Compare the deadline each attempt sees. What does `WithTimeout(ctx, total)` compute on the third pass through the loop?

## Validate

```bash
make verify
go test -race ./...
```
