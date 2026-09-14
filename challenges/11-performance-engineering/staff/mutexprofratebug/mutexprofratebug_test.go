package mutexprofratebug

import (
	"strconv"
	"testing"
	"time"
)

func TestScaleEmpty(t *testing.T) {
	got, err := Scale(nil, 100)
	if err != nil || len(got) != 0 {
		t.Errorf("Scale = %v, %v, want an empty slice and no error", got, err)
	}
}

func TestScaleRateOneIsTheCapture(t *testing.T) {
	got, err := Scale([]Record{{"a", 3, 700}}, 1)
	if err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if got[0] != (Record{"a", 3, 700}) {
		t.Errorf("Scale = %v, want [{a 3 700}]", got)
	}
}

func TestScaleSampledCapture(t *testing.T) {
	got, err := Scale([]Record{{"a", 3, 700}}, 100)
	if err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if got[0] != (Record{"a", 300, 70000}) {
		t.Errorf("Scale = %v, want [{a 300 70000}] — one reported event stands for 100", got)
	}
}

func TestScaleLeavesTheCaptureAlone(t *testing.T) {
	in := []Record{{"a", 2, 50}, {"b", 4, 90}}
	got, err := Scale(in, 50)
	if err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if in[0] != (Record{"a", 2, 50}) || in[1] != (Record{"b", 4, 90}) {
		t.Errorf("input mutated: %v", in)
	}
	if TotalDelay(got) != (50+90)*50 {
		t.Errorf("TotalDelay = %d, want %d", TotalDelay(got), (50+90)*50)
	}
}

func TestScaleRejectsDisabledProfiling(t *testing.T) {
	if _, err := Scale([]Record{{"a", 1, 1}}, 0); err == nil {
		t.Error("Scale(recs, 0) = nil error, want an error — rate 0 means nothing was sampled")
	}
}

func TestScaleSmallCountsSurviveAHighRate(t *testing.T) {
	// At rate 1000 a stack that blocked for a millisecond in total may be
	// reported once. The estimate must not round it out of the profile.
	got, err := Scale([]Record{{"rare", 1, 1000}}, 1000)
	if err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if got[0].Contentions != 1000 || got[0].DelayNanos != 1000000 {
		t.Errorf("Scale = %v, want [{rare 1000 1000000}]", got)
	}
}

func TestScaleScalesToAWholeCapture(t *testing.T) {
	const n = 1000000
	recs := make([]Record, n)
	for i := range recs {
		recs[i] = Record{"stack" + strconv.Itoa(i%1024), 2, 400}
	}
	done := make(chan []Record, 1)
	go func() {
		out, _ := Scale(recs, 100)
		done <- out
	}()
	select {
	case got := <-done:
		if len(got) != n {
			t.Fatalf("len = %d, want %d", len(got), n)
		}
		if TotalDelay(got) != int64(n)*400*100 {
			t.Errorf("TotalDelay = %d, want %d", TotalDelay(got), int64(n)*400*100)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Scale did not finish %d records in 3s", n)
	}
	small := recs[:1024]
	if got := testing.AllocsPerRun(10, func() { Scale(small, 100) }); got > 2 {
		t.Errorf("AllocsPerRun = %v, want at most 2 — one output slice, nothing per record", got)
	}
}
