package metricsrollup

import (
	"reflect"
	"testing"
)

// rollUp runs RollUp against a roomy writer and reports a panic as a failure.
func rollUp(t *testing.T, samples []int, window int) []int {
	t.Helper()

	writer := make(chan int, len(samples)+2)
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("RollUp panicked: %v", r)
			}
		}()
		RollUp(samples, window, writer)
	}()

	var got []int
	for v := range writer {
		got = append(got, v)
	}
	return got
}

func TestRollUp(t *testing.T) {
	cases := []struct {
		name    string
		samples []int
		window  int
		want    []int
	}{
		{"exact_windows", []int{1, 2, 3, 4}, 2, []int{3, 7}},
		{"trailing_partial", []int{1, 2, 3}, 2, []int{3, 3}},
		{"single_window", []int{5}, 5, []int{5}},
		{"window_one", []int{1, 2, 3}, 1, []int{1, 2, 3}},
		{"window_zero_means_one", []int{4, 5}, 0, []int{4, 5}},
		{"no_samples", nil, 2, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rollUp(t, tc.samples, tc.window)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RollUp = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWriterIsClosedExactlyOnce(t *testing.T) {
	writer := make(chan int, 8)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RollUp panicked: %v", r)
		}
	}()
	RollUp([]int{1, 2, 3, 4}, 2, writer)

	for range writer {
	}
	if _, open := <-writer; open {
		t.Error("writer was not closed")
	}
}

func TestRemoteWriteLoopTerminates(t *testing.T) {
	writer := make(chan int, 16)
	done := make(chan int, 1)

	go func() {
		total := 0
		for v := range writer {
			total += v
		}
		done <- total
	}()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("RollUp panicked: %v", r)
		}
	}()
	RollUp([]int{1, 2, 3, 4, 5}, 2, writer)

	if total := <-done; total != 15 {
		t.Errorf("remote-write total = %d, want 15", total)
	}
}
