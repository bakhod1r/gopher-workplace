package reportexport

import (
	"context"
	"errors"
	"testing"
)

var errBrokenPipe = errors.New("write: broken pipe")

func TestStreamExport(t *testing.T) {
	ledger := []string{"2024-01,opening", "2024-02,invoice", "2024-03,refund", "2024-04,closing"}

	cases := []struct {
		name      string
		request   string // live | cancelled | expired
		rows      []string
		hangUpAt  int // 1-based row index after which the client disconnects, 0 = never
		failAt    int // 1-based row index that fails to write, 0 = never
		wantRows  int
		wantErr   error
		wantCalls int
	}{
		{"empty_report", "live", nil, 0, 0, 0, nil, 0},
		{"whole_report", "live", ledger, 0, 0, 4, nil, 4},
		{"client_closes_download", "live", ledger, 2, 0, 2, context.Canceled, 2},
		{"connection_breaks", "live", ledger, 0, 3, 2, errBrokenPipe, 3},
		{"client_already_gone", "cancelled", ledger, 0, 0, 0, context.Canceled, 0},
		{"export_budget_expired", "expired", ledger, 0, 0, 0, context.DeadlineExceeded, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch tc.request {
			case "cancelled":
				cancel()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			calls := 0
			write := func(wctx context.Context, row string) error {
				calls++
				if tc.failAt == calls {
					return errBrokenPipe
				}
				if tc.hangUpAt == calls {
					cancel()
				}
				return nil
			}

			finalCalls := 0
			finalRows, finalErr := -1, error(nil)
			finalize := func(rowsWritten int, err error) {
				finalCalls++
				finalRows, finalErr = rowsWritten, err
			}

			got, err := StreamExport(ctx, tc.rows, write, finalize)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("StreamExport() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.wantRows {
				t.Errorf("StreamExport() rows = %d, want %d", got, tc.wantRows)
			}
			if calls != tc.wantCalls {
				t.Errorf("write called %d times, want %d", calls, tc.wantCalls)
			}
			if finalCalls != 1 {
				t.Fatalf("finalize called %d times, want exactly 1", finalCalls)
			}
			if finalRows != tc.wantRows || !errors.Is(finalErr, tc.wantErr) {
				t.Errorf("finalize(%d, %v), want finalize(%d, %v)", finalRows, finalErr, tc.wantRows, tc.wantErr)
			}
		})
	}
}
