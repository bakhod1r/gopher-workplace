package alertsampler

import (
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func isPage(alert string) bool { return strings.HasPrefix(alert, "p1-") }

func render(a string) string { return "page:" + a }

func closedDone() chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func TestSampleAlerts(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name   string
		done   <-chan struct{}
		alerts []string
		sample int
		want   []string
	}{
		{"two_of_three", open, []string{"p1-a", "info-b", "p1-c"}, 2,
			[]string{"page:p1-a", "page:p1-c"}},
		{"fewer_matches_than_sample", open, []string{"p1-a", "info-b"}, 5,
			[]string{"page:p1-a"}},
		{"stream_order_kept", open, []string{"p1-z", "p1-a", "p1-m"}, 3,
			[]string{"page:p1-z", "page:p1-a", "page:p1-m"}},
		{"no_matches", open, []string{"info-a", "info-b"}, 2, []string{}},
		{"sample_zero_takes_nothing", open, []string{"p1-a"}, 0, []string{}},
		{"empty_firehose", open, nil, 3, []string{}},
		{"pager_silenced", closedDone(), []string{"p1-a", "p1-b"}, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SampleAlerts(tc.done, tc.alerts, isPage, tc.sample, render)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SampleAlerts() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSampleAlertsShortCircuits(t *testing.T) {
	const n, sample = 20000, 5

	alerts := make([]string, n)
	for i := range alerts {
		alerts[i] = "p1-" + strconv.Itoa(i)
	}

	open := make(chan struct{})
	defer close(open)

	var inspected atomic.Int64
	got := SampleAlerts(open, alerts, func(a string) bool {
		inspected.Add(1)
		return isPage(a)
	}, sample, render)

	want := []string{"page:p1-0", "page:p1-1", "page:p1-2", "page:p1-3", "page:p1-4"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SampleAlerts() = %v, want %v", got, want)
	}
	if seen := inspected.Load(); seen > 40 {
		t.Errorf("filter inspected %d alerts for a sample of %d, want the pipeline to stop early", seen, sample)
	}
}

func TestSampleAlertsSkipsNoiseCheaply(t *testing.T) {
	const n = 5000

	alerts := make([]string, 0, n+2)
	for i := 0; i < n; i++ {
		alerts = append(alerts, "info-"+strconv.Itoa(i))
	}
	alerts = append(alerts, "p1-late-1", "p1-late-2")

	open := make(chan struct{})
	defer close(open)

	got := SampleAlerts(open, alerts, isPage, 2, render)
	want := []string{"page:p1-late-1", "page:p1-late-2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SampleAlerts() = %v, want %v", got, want)
	}
}
