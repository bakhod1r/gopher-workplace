# One budget for the whole call

**Level:** middle  
**Topic:** 06-design-patterns-in-go — fail fast

## Context

"Give each step a timeout" is the version everybody writes first, and it does not
bound anything: five steps with a one-second timeout each is a five-second call,
and the caller who asked for one second never gets told. Worse, a caller's own
deadline gets quietly extended by a handler that starts a fresh timer.

Fail fast says the opposite: decide the budget once, at entry, from the caller's
context and your own limit — whichever is tighter — and then refuse to start work
that budget can no longer pay for.

## Task

Implement the stubs in [failfasttimeout.go](failfasttimeout.go):

1. `Run` —
   - reject a non-positive budget (`ErrNoBudget`) and an empty pipeline
     (`ErrNoSteps`) before running anything;
   - derive **one** deadline at entry from the budget and the caller's context;
   - run the steps in order under that one context, recording completions;
   - before each step, stop if the context is already done — reporting that step
     as `Failed` and returning the context's error;
   - stop at the first step error and return it unchanged.
2. `Remaining` — time left before the context's deadline: `-1` when there is no
   deadline, `0` (never negative) when it has passed.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
New(time.Second, ok("a"), ok("b")).Run(ctx)
Output: Result{Completed: [a b]}, nil
```

**Example 2:**

```
New(60ms, slow("a",40ms), slow("b",40ms), ok("c")).Run(ctx)
Output: Result{Completed: [a], Failed: "b"}, context.DeadlineExceeded — "c" never starts
```

**Example 3:**

```
New(5*time.Second, slow("a", 2s)).Run(ctxWith30msDeadline)
Output: context.DeadlineExceeded after ~30ms — the caller's deadline is a ceiling
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | Validate and give up *before* doing work, not after; the cheapest failure is the one that never started. |
| 2 | **Budget at entry** | One `context.WithTimeout` at the top bounds the whole call; per-step timeouts bound nothing. |
| 3 | **Deadlines compose downward** | `WithTimeout` on a context that already has a tighter deadline keeps the tighter one — the ceiling cannot be raised. |
| 4 | **`defer cancel()`** | Not optional: without it the timer and the context stay alive until the deadline, even on the fast path. |
| 5 | **Checking `ctx.Err()` between steps** | Cancellation is cooperative. The gap between steps is where the pipeline gets to notice. |
| 6 | **Error identity** | Return the step's error and the context's error unwrapped, so `errors.Is` works for the caller. |
| 7 | **Reporting partial progress** | On failure the caller needs to know what already happened — `Completed` plus `Failed` is that record. |

## Hint

The whole of `Run` is: two guards, one `context.WithTimeout` with `defer cancel()`,
and a loop whose body checks `ctx.Err()` before calling the step.

## Validate

```bash
make verify
```
