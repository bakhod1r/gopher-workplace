package counterracebug

import "testing"

func TestIncOnce(t *testing.T) {
	var c Counter
	c.Inc()
	if got := c.Value(); got != 1 {
		t.Errorf("Value = %d, want 1 — the increment must reach the counter", got)
	}
}

func TestIncManyTimesSequentially(t *testing.T) {
	var c Counter
	for i := 0; i < 100; i++ {
		c.Inc()
	}
	if got := c.Value(); got != 100 {
		t.Errorf("Value = %d, want 100", got)
	}
}

func TestCountAllSingleWorker(t *testing.T) {
	if got := CountAll(50, 1); got != 50 {
		t.Errorf("CountAll = %d, want 50", got)
	}
}

func TestCountAllManyWorkers(t *testing.T) {
	if got := CountAll(1000, 8); got != 1000 {
		t.Errorf("CountAll = %d, want 1000", got)
	}
}

func TestCountAllNoItems(t *testing.T) {
	if got := CountAll(0, 4); got != 0 {
		t.Errorf("CountAll = %d, want 0", got)
	}
}
