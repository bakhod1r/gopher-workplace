package dbmigrationwaves

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errMigrate = errors.New("migration failed")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// apply fails for any migration whose name starts with "bad".
func apply(_ context.Context, name string) error {
	if strings.HasPrefix(name, "bad") {
		return errMigrate
	}
	return nil
}

func TestApplyWaves(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		waves   [][]string
		want    []string
		wantErr error
	}{
		{"two_waves", live, [][]string{{"b", "a"}, {"c"}}, []string{"a", "b", "c"}, nil},
		{"single_wave", live, [][]string{{"z", "m", "a"}}, []string{"a", "m", "z"}, nil},
		{"wave_order_beats_name_order", live, [][]string{{"z"}, {"a"}}, []string{"z", "a"}, nil},
		{"empty_wave_skipped", live, [][]string{{}, {"a"}, nil}, []string{"a"}, nil},
		{"failure_stops_later_waves", live, [][]string{{"a"}, {"bad-b"}, {"c"}}, nil, errMigrate},
		{"failure_in_first_wave", live, [][]string{{"bad-a"}}, nil, errMigrate},
		{"empty_plan", live, nil, nil, nil},
		{"deploy_cancelled", cancelled(), [][]string{{"a"}}, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyWaves(tc.ctx, tc.waves, apply)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ApplyWaves() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("ApplyWaves() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ApplyWaves() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestApplyWavesHoldsTheBarrier(t *testing.T) {
	const perWave = 25

	waves := make([][]string, 3)
	for w := range waves {
		wave := make([]string, perWave)
		for i := range wave {
			wave[i] = "w" + strconv.Itoa(w) + "-m" + strconv.Itoa(i)
		}
		waves[w] = wave
	}

	var finished atomic.Int64
	var violations atomic.Int64

	got, err := ApplyWaves(context.Background(), waves, func(_ context.Context, name string) error {
		wave, err := strconv.Atoi(name[1:strings.Index(name, "-")])
		if err != nil {
			return err
		}
		// Everything in every earlier wave must already be finished.
		if finished.Load() < int64(wave*perWave) {
			violations.Add(1)
		}
		finished.Add(1)
		return nil
	})
	if err != nil {
		t.Fatalf("ApplyWaves() error = %v", err)
	}
	if len(got) != 3*perWave {
		t.Fatalf("applied %d migrations, want %d", len(got), 3*perWave)
	}
	if v := violations.Load(); v != 0 {
		t.Errorf("%d migrations started before their wave's barrier, want 0", v)
	}
	if got[0] != "w0-m0" || got[len(got)-1] != "w2-m9" {
		t.Errorf("plan order broken: first=%q last=%q", got[0], got[len(got)-1])
	}
}

func TestApplyWavesSkipsLaterWaves(t *testing.T) {
	var calls atomic.Int64
	counting := func(ctx context.Context, name string) error {
		calls.Add(1)
		return apply(ctx, name)
	}

	waves := [][]string{{"a", "b"}, {"bad-c"}, {"d", "e", "f"}}
	if _, err := ApplyWaves(context.Background(), waves, counting); !errors.Is(err, errMigrate) {
		t.Fatalf("ApplyWaves() error = %v, want %v", err, errMigrate)
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("apply called %d times, want 3 — the third wave must never run", got)
	}
}
