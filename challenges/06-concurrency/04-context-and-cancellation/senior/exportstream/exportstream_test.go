package exportstream

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errBrokenPipe = errors.New("broken pipe")

func rows(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("row-%d", i)
	}
	return out
}

func liveDownload() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedDownload() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func timedOutDownload() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// buffering models a writer that copies into the connection's buffer and
// reports success without ever consulting the context.
func buffering(_ context.CancelFunc, seen *[]string) WriteRow {
	return func(_ context.Context, row string) error {
		*seen = append(*seen, row)
		return nil
	}
}

// leavingAtRow2 models the client closing the connection while row-2 is being
// written: the write itself still succeeds, the next row must not be attempted.
func leavingAtRow2(leave context.CancelFunc, seen *[]string) WriteRow {
	return func(_ context.Context, row string) error {
		*seen = append(*seen, row)
		if row == "row-2" {
			leave()
		}
		return nil
	}
}

func brokenAtRow3(_ context.CancelFunc, seen *[]string) WriteRow {
	return func(_ context.Context, row string) error {
		*seen = append(*seen, row)
		if row == "row-3" {
			return errBrokenPipe
		}
		return nil
	}
}

func TestStreamExport(t *testing.T) {
	cases := []struct {
		name        string
		download    func() (context.Context, context.CancelFunc)
		rows        []string
		writer      func(context.CancelFunc, *[]string) WriteRow
		wantWritten int
		wantErr     error
		wantCalls   int
	}{
		{"full_export", liveDownload, rows(5), buffering, 5, nil, 5},
		{"empty_export", liveDownload, nil, buffering, 0, nil, 0},
		{"already_abandoned", abandonedDownload, rows(5), buffering, 0, context.Canceled, 0},
		{"download_timed_out", timedOutDownload, rows(5), buffering, 0, context.DeadlineExceeded, 0},
		{"client_leaves_mid_export", liveDownload, rows(5), leavingAtRow2, 3, context.Canceled, 3},
		{"broken_pipe", liveDownload, rows(5), brokenAtRow3, 3, errBrokenPipe, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.download()
			defer cancel()

			var seen []string
			written, err := StreamExport(ctx, tc.rows, tc.writer(cancel, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("StreamExport() error = %v, want %v", err, tc.wantErr)
			}
			if written != tc.wantWritten {
				t.Errorf("StreamExport() wrote %d rows, want %d", written, tc.wantWritten)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("writer called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
		})
	}
}
