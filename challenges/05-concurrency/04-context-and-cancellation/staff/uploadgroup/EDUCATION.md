# Upload Group

## Intuition

`errgroup.WithContext(ctx)` returns a group *and* a derived context. The context is not a convenience — it is the entire fail-fast mechanism. The group cancels it as soon as any goroutine returns a non-nil error, and workers are expected to be watching it.

Passing the outer `ctx` to the workers instead compiles cleanly, reads almost identically, and quietly removes the feature. The group still collects the first error, so a test that only checks the returned error passes. What is gone is the propagation: the failing goroutine cancels a context nobody is watching, the 9,999 siblings keep uploading against a caller context that is still perfectly alive, and `group.Wait()` cannot return until the last of them finishes.

That is the staff-level twist: the observable failure is not a wrong error, it is `Wait` never returning and bandwidth burning on an upload that is already lost.

## Approach

1. Take both return values of `errgroup.WithContext` and use them both.
2. Hand `workerCtx` to every worker, so the first error cancels the rest.
3. Leave `group.Wait()` as the single join point — it returns the first non-nil error after every goroutine has finished.

## Solution

```go
func UploadAll(ctx context.Context, parts []string, put PutPart) error {
	group, workerCtx := errgroup.WithContext(ctx)

	for _, part := range parts {
		group.Go(func() error {
			return put(workerCtx, part)
		})
	}

	return group.Wait()
}
```

## Walkthrough

- `TestUploadAllSucceeds` passes with the bug: with no failure, nothing ever needs cancelling.
- `TestFirstFailureStopsTheSiblings` is the discriminator. The siblings block on `<-ctx.Done()`, so with the outer context they block forever and the bounded wrapper reports that `UploadAll` never returned.
- `TestCallerCancellationStopsTheUpload` pins the other direction: `groupCtx` is derived from `ctx`, so caller cancellation still reaches the workers after the fix.
- The pressure test fans out to 10_000 parts and asserts all 10_000 started, 9_999 were stopped, and the goroutine count settled — the fan-out collapses inside one bounded wait.

## Pitfalls

- `g, _ := errgroup.WithContext(ctx)`: the same bug, written more honestly.
- Using `groupCtx` after `Wait` returns — it is already cancelled by then.
- `group.SetLimit` plus a worker that ignores the group context: the limit bounds concurrency, not lifetime.
- Returning `nil` from a worker that was cancelled, which hides the abort and makes the group look successful.
