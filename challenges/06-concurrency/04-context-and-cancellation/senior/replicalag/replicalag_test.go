package replicalag

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errProbeRefused = errors.New("replica refused the probe")

func replicas(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("replica-%d", i)
	}
	return out
}

func liveSweep() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedSweep() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

// prober reports its context error first, then refuses the replica named in
// refuseAt, and otherwise answers a lag derived from the replica index.
func prober(refuseAt string, seen *[]string) ProbeLag {
	return func(ctx context.Context, replica string) (int, error) {
		*seen = append(*seen, replica)
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if replica == refuseAt {
			return 0, errProbeRefused
		}
		return len(replica), nil
	}
}

func TestSweepLag(t *testing.T) {
	cases := []struct {
		name      string
		sweep     func() (context.Context, context.CancelFunc)
		replicas  []string
		perProbe  time.Duration
		refuseAt  string
		wantLag   map[string]int
		wantErr   error
		wantCalls int
	}{
		{"all_replicas_answer", liveSweep, replicas(3), time.Hour, "",
			map[string]int{"replica-0": 9, "replica-1": 9, "replica-2": 9}, nil, 3},
		{"no_replicas", liveSweep, nil, time.Hour, "", map[string]int{}, nil, 0},
		{"probe_budget_too_small", liveSweep, replicas(2), 0, "",
			map[string]int{"replica-0": LagUnknown, "replica-1": LagUnknown}, nil, 2},
		{"replica_refuses_the_probe", liveSweep, replicas(3), time.Hour, "replica-1",
			map[string]int{"replica-0": 9}, errProbeRefused, 2},
		{"first_replica_refuses", liveSweep, replicas(3), time.Hour, "replica-0",
			map[string]int{}, errProbeRefused, 1},
		{"sweep_abandoned", abandonedSweep, replicas(3), time.Hour, "",
			map[string]int{}, context.Canceled, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.sweep()
			defer cancel()

			var seen []string
			lag, err := SweepLag(ctx, tc.replicas, tc.perProbe, prober(tc.refuseAt, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SweepLag() error = %v, want %v", err, tc.wantErr)
			}
			if len(lag) != len(tc.wantLag) {
				t.Fatalf("SweepLag() = %v, want %v", lag, tc.wantLag)
			}
			for replica, want := range tc.wantLag {
				if got, ok := lag[replica]; !ok || got != want {
					t.Errorf("lag[%q] = %d (present %v), want %d", replica, got, ok, want)
				}
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("probe called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
		})
	}
}
