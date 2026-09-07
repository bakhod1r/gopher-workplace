package backupwindow

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errStorageDown = errors.New("cold storage unavailable")

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func chunks(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("chunk-%d", i)
	}
	return out
}

func scheduledRun() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func cancelledRun() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

// storage records the window context it was handed and fails on the chunk
// named in failOn.
func storage(failOn string, seen *[]context.Context) UploadChunk {
	return func(ctx context.Context, chunk string) error {
		*seen = append(*seen, ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		if chunk == failOn {
			return errStorageDown
		}
		return nil
	}
}

func released(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(waitLimit):
		return false
	}
}

func TestRunBackupWindow(t *testing.T) {
	cases := []struct {
		name         string
		run          func() (context.Context, context.CancelFunc)
		chunks       []string
		failOn       string
		wantUploaded int
		wantErr      error
	}{
		{"full_backup", scheduledRun, chunks(3), "", 3, nil},
		{"single_chunk", scheduledRun, chunks(1), "", 1, nil},
		{"no_chunks", scheduledRun, nil, "", 0, nil},
		{"storage_fails", scheduledRun, chunks(3), "chunk-1", 1, errStorageDown},
		{"run_cancelled_by_scheduler", cancelledRun, chunks(3), "", 0, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.run()
			defer cancel()

			var seen []context.Context
			uploaded, err := RunBackupWindow(ctx, tc.chunks, storage(tc.failOn, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunBackupWindow() error = %v, want %v", err, tc.wantErr)
			}
			if uploaded != tc.wantUploaded {
				t.Errorf("RunBackupWindow() uploaded = %d, want %d", uploaded, tc.wantUploaded)
			}
			for i, windowCtx := range seen {
				if !released(windowCtx) {
					t.Fatalf("window context still alive after chunk %d and after the run returned — it leaked", i)
				}
			}
		})
	}
}
