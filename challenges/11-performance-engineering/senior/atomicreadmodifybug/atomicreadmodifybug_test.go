package atomicreadmodifybug

import "testing"

func TestIncSequential(t *testing.T) {
	c := &Counter{}
	for i := 0; i < 10; i++ {
		c.Inc()
	}
	if got := c.Load(); got != 10 {
		t.Errorf("Load = %d, want 10", got)
	}
}

func TestNoIncrementIsLost(t *testing.T) {
	const workers, per = 8, 50000
	got := CountConcurrently(workers, per)
	want := int64(workers * per)
	if got != want {
		t.Errorf("CountConcurrently = %d, want %d — %d increments were lost between the load and the store", got, want, want-got)
	}
}

func TestSingleWorkerIsExact(t *testing.T) {
	if got := CountConcurrently(1, 1000); got != 1000 {
		t.Errorf("CountConcurrently = %d, want 1000", got)
	}
}

func TestRepeatedRunsAreExact(t *testing.T) {
	for i := 0; i < 5; i++ {
		if got := CountConcurrently(4, 20000); got != 80000 {
			t.Errorf("run %d: CountConcurrently = %d, want 80000", i, got)
		}
	}
}

func TestZeroWork(t *testing.T) {
	if got := CountConcurrently(0, 100); got != 0 {
		t.Errorf("CountConcurrently = %d, want 0", got)
	}
}
