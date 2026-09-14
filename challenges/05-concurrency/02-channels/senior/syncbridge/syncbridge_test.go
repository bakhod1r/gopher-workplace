package syncbridge

import (
	"reflect"
	"testing"
	"time"
)

// relay calls RelayReadings with a bounded wait so a deadlocked bridge fails
// the test instead of hanging the suite.
func relay(t *testing.T, readings []int, calibrate func(int) int) []int {
	t.Helper()

	done := make(chan []int, 1)
	go func() { done <- RelayReadings(readings, calibrate) }()

	select {
	case got := <-done:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("RelayReadings never returned: the bridge deadlocked")
		return nil
	}
}

func TestRelayReadings(t *testing.T) {
	plusTen := func(raw int) int { return raw + 10 }

	cases := []struct {
		name     string
		readings []int
		want     []int
	}{
		{"three_readings", []int{1, 2, 3}, []int{11, 12, 13}},
		{"single_reading", []int{5}, []int{15}},
		{"no_readings", nil, nil},
		{"negative_readings", []int{-5, -1}, []int{5, 9}},
		{"repeated_values", []int{7, 7, 7}, []int{17, 17, 17}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := relay(t, tc.readings, plusTen)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RelayReadings = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOrderIsPreservedOverALongRun(t *testing.T) {
	readings := make([]int, 500)
	for i := range readings {
		readings[i] = i
	}
	got := relay(t, readings, func(raw int) int { return raw * 2 })
	if len(got) != 500 {
		t.Fatalf("len = %d, want 500", len(got))
	}
	for i, v := range got {
		if v != i*2 {
			t.Fatalf("value[%d] = %d, want %d", i, v, i*2)
		}
	}
}

func TestCalibrateIsCalledOncePerReading(t *testing.T) {
	calls := 0
	got := relay(t, []int{1, 2, 3, 4}, func(raw int) int {
		calls++
		return raw
	})
	if len(got) != 4 {
		t.Fatalf("got %v, want 4 values", got)
	}
	if calls != 4 {
		t.Errorf("calibrate called %d times, want 4", calls)
	}
}
