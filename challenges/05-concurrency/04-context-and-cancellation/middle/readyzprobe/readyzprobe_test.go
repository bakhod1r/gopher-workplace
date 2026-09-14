package readyzprobe

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

var errDependency = errors.New("dial tcp: connection refused")

func TestRunReadinessProbe(t *testing.T) {
	cases := []struct {
		name       string
		caller     string   // live | cancelled | expired
		names      []string // check names, in configuration order
		modes      []string // ok | fail | honours-ctx, aligned with names
		perCheck   time.Duration
		wantErrs   []error // aligned with names; nil entry = healthy
		wantReady  bool
		wantErr    error
		wantProbes int64
	}{
		{
			"all_dependencies_healthy", "live",
			[]string{"postgres", "redis", "kafka"},
			[]string{"ok", "ok", "ok"},
			time.Hour,
			[]error{nil, nil, nil}, true, nil, 3,
		},
		{
			"one_dependency_down", "live",
			[]string{"postgres", "redis", "kafka"},
			[]string{"ok", "fail", "ok"},
			time.Hour,
			[]error{nil, errDependency, nil}, false, nil, 3,
		},
		{
			"every_dependency_down", "live",
			[]string{"postgres", "redis"},
			[]string{"fail", "fail"},
			time.Hour,
			[]error{errDependency, errDependency}, false, nil, 2,
		},
		{
			"hanging_dependency_hits_its_sub_deadline", "live",
			[]string{"postgres", "redis"},
			[]string{"ok", "honours-ctx"},
			0,
			[]error{nil, context.DeadlineExceeded}, false, nil, 2,
		},
		{
			"no_dependencies_configured", "live",
			nil, nil, time.Hour,
			nil, true, nil, 0,
		},
		{
			"scrape_already_cancelled", "cancelled",
			[]string{"postgres"}, []string{"ok"}, time.Hour,
			nil, false, context.Canceled, 0,
		},
		{
			"probe_budget_expired", "expired",
			[]string{"postgres"}, []string{"ok"}, time.Hour,
			nil, false, context.DeadlineExceeded, 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.caller {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var probes atomic.Int64
			deadlines := make([]bool, len(tc.names))
			checks := make([]Check, 0, len(tc.names))
			for i, name := range tc.names {
				checks = append(checks, Check{
					Name: name,
					Probe: func(pctx context.Context) error {
						probes.Add(1)
						_, deadlines[i] = pctx.Deadline()
						switch tc.modes[i] {
						case "fail":
							return errDependency
						case "honours-ctx":
							return pctx.Err()
						}
						return nil
					},
				})
			}

			results, ready, err := RunReadinessProbe(ctx, checks, tc.perCheck)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunReadinessProbe() error = %v, want %v", err, tc.wantErr)
			}
			if ready != tc.wantReady {
				t.Errorf("RunReadinessProbe() ready = %v, want %v", ready, tc.wantReady)
			}
			if got := probes.Load(); got != tc.wantProbes {
				t.Errorf("%d probes ran, want %d", got, tc.wantProbes)
			}
			if len(results) != len(tc.wantErrs) {
				t.Fatalf("RunReadinessProbe() returned %d results, want %d", len(results), len(tc.wantErrs))
			}
			for i, result := range results {
				if result.Name != tc.names[i] {
					t.Errorf("result %d is %q, want %q — results must keep configuration order", i, result.Name, tc.names[i])
				}
				if !errors.Is(result.Err, tc.wantErrs[i]) {
					t.Errorf("result %q err = %v, want %v", result.Name, result.Err, tc.wantErrs[i])
				}
				if !deadlines[i] {
					t.Errorf("check %q ran without a deadline, want its own sub-deadline", result.Name)
				}
			}
		})
	}
}
