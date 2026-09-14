package blockratecountbug

import (
	"reflect"
	"testing"
)

func TestEstimateScalesBySampleRate(t *testing.T) {
	got := Estimate([]Site{{"a", 3, 0}}, 100)
	want := map[string]int64{"a": 300}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Estimate = %v, want %v — one sample stands for `rate` events", got, want)
	}
}

func TestEstimateRateOneIsExact(t *testing.T) {
	got := Estimate([]Site{{"a", 7, 0}}, 1)
	if !reflect.DeepEqual(got, map[string]int64{"a": 7}) {
		t.Errorf("Estimate = %v, want map[a:7]", got)
	}
}

func TestEstimateSeveralSites(t *testing.T) {
	got := Estimate([]Site{{"a", 2, 0}, {"b", 5, 0}}, 10)
	want := map[string]int64{"a": 20, "b": 50}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Estimate = %v, want %v", got, want)
	}
}

func TestEstimateRepeatedSiteAccumulates(t *testing.T) {
	got := Estimate([]Site{{"a", 1, 0}, {"a", 2, 0}}, 10)
	if !reflect.DeepEqual(got, map[string]int64{"a": 30}) {
		t.Errorf("Estimate = %v, want map[a:30]", got)
	}
}

func TestEstimateProfilingOff(t *testing.T) {
	got := Estimate([]Site{{"a", 5, 0}}, 0)
	if !reflect.DeepEqual(got, map[string]int64{"a": 0}) {
		t.Errorf("Estimate = %v, want map[a:0]", got)
	}
}
