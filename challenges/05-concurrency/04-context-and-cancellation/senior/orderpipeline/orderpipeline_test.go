package orderpipeline

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errCardDeclined = errors.New("card declined")

// stage reports its context error first, like any stage calling a real client,
// and fails when failAt matches its index.
func stages(n, failAt int, seen *[]int) []Stage {
	out := make([]Stage, n)
	for i := range out {
		out[i] = func(ctx context.Context) error {
			*seen = append(*seen, i)
			if err := ctx.Err(); err != nil {
				return err
			}
			if i == failAt {
				return errCardDeclined
			}
			return nil
		}
	}
	return out
}

func liveOrder() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func cancelledOrder() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredOrder() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestRunPipeline(t *testing.T) {
	cases := []struct {
		name      string
		order     func() (context.Context, context.CancelFunc)
		stages    int
		failAt    int
		wantDone  int
		wantErr   error
		wantCalls int
	}{
		{"whole_pipeline", liveOrder, 4, -1, 4, nil, 4},
		{"single_stage", liveOrder, 1, -1, 1, nil, 1},
		{"no_stages", liveOrder, 0, -1, 0, nil, 0},
		{"card_declined", liveOrder, 4, 1, 1, errCardDeclined, 2},
		{"order_cancelled", cancelledOrder, 4, -1, 0, context.Canceled, 1},
		{"order_expired", expiredOrder, 4, -1, 0, context.DeadlineExceeded, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.order()
			defer cancel()

			var seen []int
			done, err := RunPipeline(ctx, stages(tc.stages, tc.failAt, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunPipeline() error = %v, want %v", err, tc.wantErr)
			}
			if done != tc.wantDone {
				t.Errorf("RunPipeline() done = %d, want %d", done, tc.wantDone)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("stages called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
		})
	}
}
