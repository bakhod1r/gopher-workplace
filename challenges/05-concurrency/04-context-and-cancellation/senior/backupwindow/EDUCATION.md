# The Window That Never Closed

## Intuition

Cleanup written into an error path feels complete because the error path is the one you thought about. Here the watcher cancels the window when the scheduler kills the run, and simply returns when the run finishes — so every *successful* backup leaves a live context and a parent registration behind. The happy path is a path.

## Approach

1. In the `done` branch, call `cancel()` before returning.
2. Keep the `ctx.Done()` branch as it is; both arms now release the context.
3. `close(done)` on every exit from the upload loop so the watcher always wakes.
4. The upload loop itself is unchanged: report what cold storage accepted, and any error.

## Solution

```go
// Package backupwindow — Gopher Workplace challenge.
package backupwindow

import "context"

// UploadChunk ships one chunk of the backup to cold storage.
type UploadChunk func(ctx context.Context, chunk string) error

// RunBackupWindow uploads every chunk of a nightly backup under a window
// context, watched by a small goroutine that ends the window when the scheduler
// cancels the run. However the window ends — cancelled or completed — the
// window context has to be released: a nightly job that leaks one context per
// run leaks one per night, forever.
//
// Examples:
//
//	RunBackupWindow(ctx, 3 chunks, cold storage) => 3, nil
//	RunBackupWindow(ctx, 3 chunks, storage down) => 1, errStorageDown
//	RunBackupWindow(cancelled ctx, 3 chunks, ok) => 0, context.Canceled
func RunBackupWindow(ctx context.Context, chunks []string, upload UploadChunk) (int, error) {
	windowCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	go func() {
		select {
		case <-done:
			cancel()
			return
		case <-ctx.Done():
			cancel()
		}
	}()

	uploaded := 0
	for _, chunk := range chunks {
		if err := upload(windowCtx, chunk); err != nil {
			close(done)
			return uploaded, err
		}
		uploaded++
	}
	close(done)
	return uploaded, nil
}
```

## Walkthrough

- `full_backup` uploads three chunks and closes `done` on the way out.
- With the defect the watcher takes the `done` branch and returns without cancelling, so the window context stays live after the function returns.
- The test kept that context and waits for it to finish; the bounded wait runs out and reports the leak.
- Adding `cancel()` to the branch ends the window in the same instant the run does — and `run_cancelled_by_scheduler` still works through the other arm.

## Pitfalls

- The defect: the watcher's `done` branch returns without calling `cancel()`, leaking the window context on every successful run. Fix: `cancel()` in that branch too.
- A plain `defer cancel()` in `RunBackupWindow` would also fix it — but only if nothing else relies on the watcher's arms.
- Closing `done` on only one return path, which strands the watcher goroutine as well.
- Assuming a cancelled parent cleans up children: it does, which is why only the success path leaks here.
