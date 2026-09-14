package migrationsteps

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

var errDDL = errors.New("cannot add column: relation locked")

func TestApplySchema(t *testing.T) {
	names := []string{"add_column", "backfill", "drop_old"}

	cases := []struct {
		name        string
		deploy      string // live | cancelled | expired
		steps       []string
		failAt      int // 1-based step whose Apply fails, 0 = never
		cancelAt    int // 1-based step whose Apply cancels the deploy, 0 = never
		wantApplied []string
		wantErr     error
		wantUndone  []string
	}{
		{"nothing_to_migrate", "live", nil, 0, 0, nil, nil, nil},
		{"whole_set_applies", "live", names, 0, 0, names, nil, nil},
		{"second_step_fails", "live", names, 2, 0, nil, errDDL, []string{"add_column"}},
		{"first_step_fails", "live", names, 1, 0, nil, errDDL, nil},
		{"deploy_cancelled_mid_set", "live", names, 0, 2, nil, context.Canceled, []string{"backfill", "add_column"}},
		{"deploy_already_aborted", "cancelled", names, 0, 0, nil, context.Canceled, nil},
		{"deploy_window_expired", "expired", names, 0, 0, nil, context.DeadlineExceeded, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, abort := context.WithCancel(context.Background())
			defer abort()
			switch tc.deploy {
			case "cancelled":
				abort()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			var appliedOrder, undoneOrder []string
			undoSawErr := error(nil)
			undoHadDeadline := true

			steps := make([]Step, 0, len(tc.steps))
			for i, name := range tc.steps {
				position := i + 1
				steps = append(steps, Step{
					Name: name,
					Apply: func(actx context.Context) error {
						if tc.failAt == position {
							return errDDL
						}
						appliedOrder = append(appliedOrder, name)
						if tc.cancelAt == position {
							abort()
						}
						return nil
					},
					Undo: func(uctx context.Context) error {
						undoneOrder = append(undoneOrder, name)
						if err := uctx.Err(); err != nil {
							undoSawErr = err
						}
						if _, ok := uctx.Deadline(); !ok {
							undoHadDeadline = false
						}
						return nil
					},
				})
			}

			applied, err := ApplySchema(ctx, steps, time.Hour)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ApplySchema() error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(applied, tc.wantApplied) {
				t.Errorf("ApplySchema() applied = %v, want %v", applied, tc.wantApplied)
			}
			if !slices.Equal(undoneOrder, tc.wantUndone) {
				t.Fatalf("undo order = %v, want %v", undoneOrder, tc.wantUndone)
			}
			if len(undoneOrder) == 0 {
				return
			}
			if undoSawErr != nil {
				t.Errorf("rollback context Err() = %v, want nil — a rollback must not be cancellable by the deploy", undoSawErr)
			}
			if !undoHadDeadline {
				t.Error("rollback context carried no deadline, want the rollback budget")
			}
		})
	}
}
