# Deadline Split

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A pipeline splits whatever time is left across its steps, holding back a reserve — once, for the whole pipeline — to pay for writing the response after the last step. Each step then runs under a context carrying its share.

The code in [deadlinesplit.go](deadlinesplit.go) compiles and behaves impeccably when the request budget is generous. Under a tight deadline it hands steps a context that is already expired, and the pipeline reports `DeadlineExceeded` for work it never attempted. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `StepBudget` so that:

1. The reserve is subtracted **once** from the remaining time, not once per step.
2. A returned budget is always strictly positive; when none exists, `ErrNoBudget` is returned instead.
3. A step context built from the result is never already expired when it is handed out.
4. Under 100_000 derive-and-cancel cycles the goroutine count stays bounded and every context ends as `context.Canceled`.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
StepBudget(time.Second, 4, 100*time.Millisecond)         => 225ms, nil
```

**Example 2:**

```
StepBudget(100*time.Millisecond, 4, 50*time.Millisecond) => 12.5ms, nil
```

**Example 3:**

```
StepBudget(40*time.Millisecond, 4, 50*time.Millisecond)  => 0, ErrNoBudget
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Where the reserve belongs** | Held back once from the whole budget, not deducted from each share. |
| 2 | **Durations are signed** | The subtraction happily goes negative, and `WithTimeout` accepts it — producing an expired child. |
| 3 | **Fail loudly, not silently** | `ErrNoBudget` tells the caller the pipeline cannot run; an expired context blames the first step. |
| 4 | **Order of operations** | `(remaining − reserve) / steps` and `remaining/steps − reserve` agree only when `steps == 1`. |

## Hint

Work the second example by hand with both orderings, then ask what `context.WithTimeout` does with a negative duration.

## Validate

```bash
make verify
go test -race ./...
```
