package metricsrollup

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errParse = errors.New("unparsable metric line")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// parse reads "name:value" lines and rejects anything else.
func parse(_ context.Context, line string) (Sample, error) {
	name, raw, ok := strings.Cut(line, ":")
	if !ok {
		return Sample{}, errParse
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return Sample{}, errParse
	}
	return Sample{Metric: name, Value: v}, nil
}

func TestRollupSamples(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name    string
		ctx     context.Context
		lines   []string
		workers int
		want    []Rollup
		wantErr error
	}{
		{"one_metric", live, []string{"cpu:2", "cpu:3"}, 2,
			[]Rollup{{Metric: "cpu", Count: 2, Sum: 5}}, nil},
		{"sorted_by_name", live, []string{"rss:1", "cpu:2", "rss:4"}, 3,
			[]Rollup{{Metric: "cpu", Count: 1, Sum: 2}, {Metric: "rss", Count: 2, Sum: 5}}, nil},
		{"single_worker", live, []string{"cpu:1", "cpu:1", "cpu:1"}, 1,
			[]Rollup{{Metric: "cpu", Count: 3, Sum: 3}}, nil},
		{"worker_count_floored", live, []string{"cpu:7"}, 0,
			[]Rollup{{Metric: "cpu", Count: 1, Sum: 7}}, nil},
		{"negative_values", live, []string{"drift:-2", "drift:5"}, 2,
			[]Rollup{{Metric: "drift", Count: 2, Sum: 3}}, nil},
		{"unparsable_line", live, []string{"cpu:1", "bad-line"}, 2, nil, errParse},
		{"nothing_scraped", live, nil, 2, nil, nil},
		{"scrape_cancelled", cancelled(), []string{"cpu:1"}, 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RollupSamples(tc.ctx, tc.lines, tc.workers, parse)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RollupSamples() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("RollupSamples() = %v, want nil rollups on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RollupSamples() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRollupSamplesLosesNoSample(t *testing.T) {
	const metrics, perMetric = 20, 250

	var lines []string
	for m := 0; m < metrics; m++ {
		for i := 0; i < perMetric; i++ {
			lines = append(lines, "m"+strconv.Itoa(m)+":1")
		}
	}

	var calls atomic.Int64
	got, err := RollupSamples(context.Background(), lines, 8, func(ctx context.Context, l string) (Sample, error) {
		calls.Add(1)
		return parse(ctx, l)
	})
	if err != nil {
		t.Fatalf("RollupSamples() error = %v", err)
	}
	if calls.Load() != int64(len(lines)) {
		t.Errorf("parse called %d times, want %d", calls.Load(), len(lines))
	}
	if len(got) != metrics {
		t.Fatalf("got %d rollups, want %d", len(got), metrics)
	}
	for i, r := range got {
		if r.Count != perMetric || r.Sum != perMetric {
			t.Fatalf("rollup[%d] = %+v, want Count=Sum=%d — lost updates mean an unguarded map", i, r, perMetric)
		}
		if i > 0 && got[i-1].Metric > r.Metric {
			t.Fatalf("rollups not sorted: %q before %q", got[i-1].Metric, r.Metric)
		}
	}
}
