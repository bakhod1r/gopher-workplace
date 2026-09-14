package movingavgwindowbug

import (
	"reflect"
	"testing"
)

func TestMovingAvgWindowTwo(t *testing.T) {
	got := MovingAvg([]float64{1, 2, 3, 4}, 2)
	want := []float64{1.5, 2.5, 3.5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MovingAvg = %v, want %v — each window drops the sample that left it", got, want)
	}
}

func TestMovingAvgWindowThree(t *testing.T) {
	got := MovingAvg([]float64{1, 2, 3, 4, 5}, 3)
	want := []float64{2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MovingAvg = %v, want %v", got, want)
	}
}

func TestMovingAvgWindowOne(t *testing.T) {
	got := MovingAvg([]float64{5, 7}, 1)
	want := []float64{5, 7}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MovingAvg = %v, want %v", got, want)
	}
}

func TestMovingAvgWindowEqualsLength(t *testing.T) {
	got := MovingAvg([]float64{2, 4}, 2)
	if !reflect.DeepEqual(got, []float64{3}) {
		t.Errorf("MovingAvg = %v, want [3]", got)
	}
}

func TestMovingAvgWindowTooWide(t *testing.T) {
	got := MovingAvg([]float64{1}, 5)
	if got == nil || len(got) != 0 {
		t.Errorf("MovingAvg = %v, want empty non-nil slice", got)
	}
}
