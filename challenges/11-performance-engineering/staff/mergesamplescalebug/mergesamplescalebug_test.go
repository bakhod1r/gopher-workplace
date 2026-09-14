package mergesamplescalebug

import (
	"strconv"
	"testing"
	"time"
)

const (
	ms10 = int64(10000000)
	ms1  = int64(1000000)
)

func TestMergeNoProfiles(t *testing.T) {
	if got := Merge(nil); len(got) != 0 {
		t.Errorf("Merge = %v, want an empty map", got)
	}
}

func TestMergeSingleProfileScalesByPeriod(t *testing.T) {
	got := Merge([]Profile{{PeriodNanos: ms10, Counts: map[string]int64{"a": 3}}})
	if got["a"] != 3*ms10 {
		t.Errorf("a = %d, want %d — a sample count is not a duration", got["a"], 3*ms10)
	}
}

func TestMergeAcrossSamplingRates(t *testing.T) {
	got := Merge([]Profile{
		{PeriodNanos: ms10, Counts: map[string]int64{"a": 3}},
		{PeriodNanos: ms1, Counts: map[string]int64{"a": 5}},
	})
	want := 3*ms10 + 5*ms1
	if got["a"] != want {
		t.Errorf("a = %d, want %d", got["a"], want)
	}
}

func TestFastCaptureDoesNotDominate(t *testing.T) {
	// Both captures observed one second of CPU on their own stack. The
	// high-rate capture holds ten times as many samples for it.
	got := Merge([]Profile{
		{PeriodNanos: ms10, Counts: map[string]int64{"slow": 100}},
		{PeriodNanos: ms1, Counts: map[string]int64{"fast": 1000}},
	})
	if got["slow"] != got["fast"] {
		t.Errorf("slow = %d, fast = %d — equal CPU time must merge to equal values whatever rate it was sampled at",
			got["slow"], got["fast"])
	}
	if TotalNanos(got) != 2000000000 {
		t.Errorf("TotalNanos = %d, want 2000000000", TotalNanos(got))
	}
}

func TestMergeScales(t *testing.T) {
	const (
		captures = 200
		stacks   = 5000
	)
	profiles := make([]Profile, captures)
	for i := range profiles {
		period := ms1
		if i%2 == 0 {
			period = ms10
		}
		counts := make(map[string]int64, stacks)
		for j := 0; j < stacks; j++ {
			counts["stack"+strconv.Itoa(j)] = 1
		}
		profiles[i] = Profile{PeriodNanos: period, Counts: counts}
	}
	want := int64(captures/2) * (ms1 + ms10) * stacks
	done := make(chan map[string]int64, 1)
	go func() { done <- Merge(profiles) }()
	select {
	case got := <-done:
		if len(got) != stacks {
			t.Errorf("len = %d, want %d", len(got), stacks)
		}
		if TotalNanos(got) != want {
			t.Errorf("TotalNanos = %d, want %d", TotalNanos(got), want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Merge did not finish %d captures in 3s — the cost must be one pass over the samples", captures)
	}
}
