# Cancelled Requests Keep Burning CPU Until Their Queue Runs Out

## Intuition

The queue is filled and closed before the workers start, so `for i := range jobs` ends only when the last job has been taken. Cancelling the context does not touch that channel. `FanOut` returns `ctx.Err()` faithfully — after doing every unit of work the caller asked it to abandon.

## Approach

1. Before running a job, test whether the context is already done.
2. If it is, return from the worker; the deferred `wg.Done` releases `Wait`.

## Solution

```go
select {
case <-ctx.Done():
	return
default:
}
out[i] = f(items[i])
```

The `default` branch is what keeps this a test rather than a wait: an un-cancelled context falls straight through to the work.

## Walkthrough

Every visible contract is honoured by the buggy version. The error is right, the results are right, no goroutine leaks — `wg.Wait()` guarantees they all exit, eventually. "Eventually" is the whole defect, and it is invisible to any test that only checks the return values.

`TestFanOutStopsWorkingWhenCancelled` counts calls to `f` and caps them just above the cancellation point, which is the direct statement of the ceiling. `TestFanOutWithSlowWorkShutsDownPromptly` makes each item cost a millisecond and requires the call to return within three seconds of cancellation; a worker that drains 20,000 queued items cannot.

## Pitfalls

- Checking `ctx.Done()` once before the loop instead of once per job: cancellation that arrives mid-run is then ignored.
- Using a blocking `select` over `ctx.Done()` and `jobs` without a `default`, and forgetting that a closed `jobs` channel is always ready, so the two cases race.
- Returning from the worker without a deferred `wg.Done`, which turns a runaway fan-out into a permanent hang.
