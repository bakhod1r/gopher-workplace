package latencyunitbug

import (
	"reflect"
	"testing"
	"time"
)

func TestMillisKeepsFraction(t *testing.T) {
	got := Millis([]time.Duration{1500 * time.Microsecond})
	if !reflect.DeepEqual(got, []float64{1.5}) {
		t.Errorf("Millis = %v, want [1.5] — sub-millisecond precision must survive", got)
	}
}

func TestMillisSubMillisecond(t *testing.T) {
	got := Millis([]time.Duration{250 * time.Microsecond})
	if !reflect.DeepEqual(got, []float64{0.25}) {
		t.Errorf("Millis = %v, want [0.25] — fast requests must not read as zero", got)
	}
}

func TestMillisWholeMilliseconds(t *testing.T) {
	got := Millis([]time.Duration{2 * time.Millisecond, 10 * time.Millisecond})
	if !reflect.DeepEqual(got, []float64{2, 10}) {
		t.Errorf("Millis = %v, want [2 10]", got)
	}
}

func TestMillisSecond(t *testing.T) {
	got := Millis([]time.Duration{time.Second})
	if !reflect.DeepEqual(got, []float64{1000}) {
		t.Errorf("Millis = %v, want [1000]", got)
	}
}

func TestMillisEmpty(t *testing.T) {
	got := Millis(nil)
	if got == nil || len(got) != 0 {
		t.Errorf("Millis = %v, want empty non-nil slice", got)
	}
}
