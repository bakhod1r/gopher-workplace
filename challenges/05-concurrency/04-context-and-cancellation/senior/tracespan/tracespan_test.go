package tracespan

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errCollectorDown = errors.New("collector refused the batch")

func batches(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("batch-%d", i)
	}
	return out
}

// collector reports its context error first, the way a real exporter client
// does, and fails on the batch named in downAt.
func collector(downAt string, seen *[]string, sawDeadline *bool) SendBatch {
	return func(ctx context.Context, batch string) error {
		*seen = append(*seen, batch)
		if _, ok := ctx.Deadline(); ok {
			*sawDeadline = true
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if batch == downAt {
			return errCollectorDown
		}
		return nil
	}
}

func liveAgent() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func stoppedAgent() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func TestExportSpans(t *testing.T) {
	cases := []struct {
		name      string
		agent     func() (context.Context, context.CancelFunc)
		budget    time.Duration
		batches   []string
		downAt    string
		wantSent  int
		wantErr   error
		wantCalls int
	}{
		{"full_flush", liveAgent, time.Minute, batches(3), "", 3, nil, 3},
		{"single_batch", liveAgent, time.Minute, batches(1), "", 1, nil, 1},
		{"nothing_to_export", liveAgent, time.Minute, nil, "", 0, ErrNoBatches, 0},
		{"collector_down", liveAgent, time.Minute, batches(3), "batch-1", 1, errCollectorDown, 2},
		{"agent_stopped", stoppedAgent, time.Minute, batches(3), "", 0, context.Canceled, 1},
		{"budget_already_spent", liveAgent, 0, batches(3), "", 0, context.DeadlineExceeded, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.agent()
			defer cancel()

			var seen []string
			sawDeadline := false
			sent, err := ExportSpans(ctx, tc.budget, tc.batches, collector(tc.downAt, &seen, &sawDeadline))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ExportSpans() error = %v, want %v", err, tc.wantErr)
			}
			if sent != tc.wantSent {
				t.Errorf("ExportSpans() sent = %d, want %d", sent, tc.wantSent)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("collector called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
			if len(seen) > 0 && !sawDeadline {
				t.Error("export context carried no deadline, want the flush budget applied")
			}
		})
	}
}
