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
			// CHANGE CODE BELOW THIS LINE
			return
			// CHANGE CODE ABOVE THIS LINE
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
