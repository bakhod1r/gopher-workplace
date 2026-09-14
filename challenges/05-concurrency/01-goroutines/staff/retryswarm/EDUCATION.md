# Retry Swarm

## Intuition

The planted code launches all `maxAttempts` tries of a task at once and then picks a winner: nil if any attempt succeeded, otherwise the last error. Every assertion about the *returned value* passes. The damage is entirely in the calls that were made — the upstream is charged `maxAttempts` times for a task that succeeded on the first try, and two tries of the same task can be in flight together.

That is the staff-level point: a retry is not a parallel search. Attempt *n+1* only exists because attempt *n* failed, which is a data dependency — running the two concurrently means running the second one for a reason that has not happened yet.

Parallelism is still the whole point of the swarm; it just belongs one level up, across independent tasks.

## Approach

1. Keep one goroutine per task — that is the axis that is genuinely independent.
2. Inside it, loop the attempts sequentially and `break` on the first success.
3. Return the last error, which is nil exactly when the loop broke early.

## Solution

```go
var err error
for n := 0; n < maxAttempts; n++ {
	if err = do(task, n); err == nil {
		break
	}
}
out[i] = err
```

## Walkthrough

- The fake upstream records the exact sequence of attempt numbers per task and flips an `overlap` flag if a task is ever re-entered while in flight.
- `first_try` is the sharpest small case: the buggy version returns `nil` correctly but calls the upstream three times.
- `exhausted` and `single_attempt` pin the failure path, so a "fix" that stops retrying altogether is caught.
- The 20_000-task pressure test asserts two attempts per sampled task and no overlap, then settles the goroutine count — proving the fix keeps cross-task concurrency instead of serialising everything into one loop.
- `runtime.Gosched()` inside the fake widens the window in which an overlapping attempt would be observed.

## Pitfalls

- Speculative retries against non-idempotent endpoints — fast, and wrong in a way that shows up on a customer's statement.
- Serialising the *tasks* to fix the overlap: correct, and it throws away all the parallelism; the goroutine settle plus the size of the batch is what keeps you honest.
- Treating "returned the right error" as the contract when the side effects are the contract.
- Writing `errs[n]` from parallel goroutines and assuming that is the only hazard — those writes are race-free; the calls are the bug.
