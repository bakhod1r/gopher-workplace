package strategydefaultbug

import (
	"slices"
	"testing"
)

func TestFixedStrategy(t *testing.T) {
	if got := NewClient(Fixed(50), 3).Waits(); !slices.Equal(got, []int{50, 50, 50}) {
		t.Errorf("Waits() = %v, want [50 50 50]", got)
	}
}

func TestExponentialStrategy(t *testing.T) {
	if got := NewClient(Exponential(10), 4).Waits(); !slices.Equal(got, []int{10, 20, 40, 80}) {
		t.Errorf("Waits() = %v, want [10 20 40 80]", got)
	}
}

func TestNilStrategyUsesDefault(t *testing.T) {
	got := NewClient(nil, 3).Waits()
	if !slices.Equal(got, []int{100, 100, 100}) {
		t.Errorf("Waits() = %v, want [100 100 100]", got)
	}
}

func TestNilStrategyTotal(t *testing.T) {
	if got := NewClient(nil, 4).TotalWait(); got != 400 {
		t.Errorf("TotalWait() = %d, want 400", got)
	}
}

func TestTotalWait(t *testing.T) {
	if got := NewClient(Exponential(10), 3).TotalWait(); got != 70 {
		t.Errorf("TotalWait() = %d, want 70", got)
	}
}

func TestZeroTries(t *testing.T) {
	if got := NewClient(nil, 0).Waits(); len(got) != 0 {
		t.Errorf("Waits() = %v, want empty", got)
	}
}

func TestClientsAreIndependent(t *testing.T) {
	a := NewClient(Fixed(5), 2)
	b := NewClient(nil, 2)
	if got := a.Waits(); !slices.Equal(got, []int{5, 5}) {
		t.Errorf("a.Waits() = %v, want [5 5]", got)
	}
	if got := b.Waits(); !slices.Equal(got, []int{100, 100}) {
		t.Errorf("b.Waits() = %v, want [100 100]", got)
	}
}
