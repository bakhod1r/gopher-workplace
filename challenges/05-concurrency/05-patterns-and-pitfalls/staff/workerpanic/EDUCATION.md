# Worker Panic

## Intuition

A panic unwinds one goroutine, and if nothing recovers it the runtime kills the *process*. There is no supervisor, no per-goroutine isolation, and nothing the parent can do about it: `wg.Wait()` does not catch panics, and neither does the caller of `Run`.

So untrusted work needs a recover, and *where* it goes is the whole design. `defer recover()` at the top of the worker would keep the process alive but end that worker — the remaining tasks in `jobs` would be shared out among fewer and fewer workers, and with enough panics the pool empties. Wrapping each task in its own function literal gives the recover a frame that returns after one task, so the worker carries on with the next.

The recovered value is then just another result: the batch's contract is one result per task, and a failure is a result with an error in it.

## Approach

1. Wrap the per-task work in a function literal called immediately.
2. Defer a `recover` inside it, writing an error result on the panic path.
3. Write the value result on the normal path, and let the worker continue.

## Solution

```go
func() {
	defer func() {
		if r := recover(); r != nil {
			out[i] = Result{Task: tasks[i], Err: errFromPanic(r)}
		}
	}()
	out[i] = Result{Task: tasks[i], Val: do(tasks[i])}
}()
```

## Walkthrough

- `TestRunProcessesEveryTask` passes with the bug — nothing panics, so the missing recover is invisible.
- `TestOnePanickingTaskDoesNotKillTheBatch` is the discriminator, and with the bug the test *binary* dies with `panic: nil map write`, which is precisely the production failure.
- `TestManyPanicsStillCompleteTheBatch` rules out recovering at the worker level: a third of 5_000 tasks panic, so a pool that loses a worker per panic would stall, and the bounded wait reports it.
- `TestPanicValueIsReported` requires the recovered value to be wrapped, so `errors.Is` still finds the original error — the file already provides `errFromPanic` for that.
- Writing `out[i]` from several workers is safe because each index is written by exactly one task; the ordering comes from the index, not from completion.

## Pitfalls

- No recover around untrusted code — the defect here, and it is a whole-process outage.
- `defer recover()` at the top of the worker loop: the process survives, the worker does not, and the pool drains away.
- Recovering and dropping the value: the task then reports success with a zero result, which is worse than failing.
- Re-panicking after recording the error: the process dies anyway, just with a better log line.
