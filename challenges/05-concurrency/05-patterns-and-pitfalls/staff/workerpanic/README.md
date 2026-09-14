# Worker Panic

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The tasks are customer-supplied templates rendered by third-party code. One of them panicking is an ordinary Tuesday — a nil map write, a bad index — and it must fail *that* task only.

A panic in a worker goroutine that nobody recovers is not a failed task: it unwinds that goroutine and takes the whole process with it, and with the process goes every other customer's batch. The helper for turning a recovered value into an error is already in the file.

The code in [workerpanic.go](workerpanic.go) compiles and processes healthy batches correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. A healthy batch produces one result per task, in task order, with no errors.
2. A panicking task is reported as an error in its own result.
3. Every other task in the batch still completes normally.
4. A batch where a third of the tasks panic still finishes, with exactly those tasks failed.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
100 healthy tasks    => 100 values, no errors
```

**Example 2:**

```
task 42 panics       => result 42 carries an error, the rest succeed
```

**Example 3:**

```
panic(err)           => the result's error wraps err
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Panics do not cross goroutines** | An unrecovered panic in any goroutine kills the whole process. |
| 2 | **`recover` is per goroutine, per frame** | It only works inside a deferred function of the frame that is unwinding. |
| 3 | **A function literal per task** | The recover must not end the worker; wrapping one task gives it a frame to return to. |
| 4 | **Turn the panic into a result** | The batch's contract is one result per task, failures included. |

## Hint

Where would a deferred `recover()` have to sit so that the worker survives the task and moves on to the next one?

## Validate

```bash
make verify
go test -race ./...
```
