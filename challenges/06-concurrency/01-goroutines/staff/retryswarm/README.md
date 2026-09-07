# Retry Swarm

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Thousands of writes are pushed to a flaky upstream at once. Each write may need retrying, but the upstream is **not idempotent**: two attempts for the same task in flight together double-charge a customer, and an attempt made after the task already succeeded charges them again. Parallelism belongs *across* tasks; within one task the attempts are strictly one after another, and they stop at the first success.

The code in [retryswarm.go](retryswarm.go) compiles and returns the right errors. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. A task that succeeds on its first attempt is attempted exactly once.
2. A task that fails once is attempted exactly twice, the second starting only after the first failed.
3. A task that never succeeds is attempted `maxAttempts` times and reports its last error.
4. 20_000 tasks are still driven concurrently, with no goroutine left behind.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Run([]int{0, 1}, 3, alwaysOK)         => [nil nil], one attempt per task
```

**Example 2:**

```
Run([]int{0}, 3, failsOnceThenWorks)  => [nil], attempts 0 then 1
```

**Example 3:**

```
Run([]int{0}, 3, alwaysFails)         => [err], attempts 0, 1, 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Retry is inherently sequential** | Attempt *n+1* exists only because attempt *n* failed — that is a data dependency. |
| 2 | **Where parallelism belongs** | Between independent tasks, not between the tries of one task. |
| 3 | **Non-idempotent work** | Duplicate calls are not "wasted work"; they are wrong answers with side effects. |
| 4 | **Goroutines are not free correctness** | Speculating on every attempt buys latency by paying with duplicated writes. |

## Hint

Count the calls the upstream sees for a task that succeeds immediately. How many attempts had already been launched before that success was known?

## Validate

```bash
make verify
go test -race ./...
```
