# Handles Pile Up Until The Loop Finishes

## Intuition

`defer` schedules work for when the *function* returns. Written inside a loop, it queues one release per iteration and runs none of them until the whole batch is done, so the number of resources held grows to the number of items.

## Approach

1. Release at the end of the iteration instead of deferring — but make sure the `continue` path releases too.
2. The tidiest way is to give the body its own function, so `defer` regains a per-iteration scope.

## Solution

```go
func() {
	defer t.Close()
	if it == "" {
		return
	}
	n++
}()
```

An explicit `t.Close()` before both the `continue` and the end of the body is equally correct, and cheaper; the closure is preferred when the body can panic or has several exit paths.

## Walkthrough

With a thousand items, the buggy version reaches a peak of a thousand simultaneously held resources and then closes them all as `ProcessAll` returns. `Live()` afterwards is 0 either way, which is why a test that only checks for leaks passes. `Peak()` is the measurement that distinguishes them, and it is the one that maps to the real failure: file descriptor exhaustion mid-batch.

## Pitfalls

- Moving `t.Close()` to just before `continue` and forgetting the normal path, or the reverse.
- Deferring inside a loop that also acquires a lock — the same shape, but it deadlocks rather than merely exhausting.
- Assuming the deferred calls are cheap: a thousand queued defers also hold their captured arguments alive for the whole function.
