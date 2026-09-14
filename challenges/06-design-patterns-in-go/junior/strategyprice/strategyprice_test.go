package strategyprice

import "testing"

func TestNoDiscount(t *testing.T) {
	if got := NoDiscount(350); got != 350 {
		t.Errorf("NoDiscount(350) = %d, want 350", got)
	}
}

func TestTotalNilStrategy(t *testing.T) {
	if got := Total([]int{100, 250}, nil); got != 350 {
		t.Errorf("Total(_, nil) = %d, want 350", got)
	}
}

func TestPercentOff(t *testing.T) {
	if got := Total([]int{100, 250}, PercentOff(10)); got != 315 {
		t.Errorf("Total(350, PercentOff(10)) = %d, want 315", got)
	}
	if got := Total([]int{100}, PercentOff(100)); got != 0 {
		t.Errorf("PercentOff(100) = %d, want 0", got)
	}
	if got := Total([]int{100}, PercentOff(0)); got != 100 {
		t.Errorf("PercentOff(0) = %d, want 100", got)
	}
}

func TestPercentOffRoundsDownTheDiscount(t *testing.T) {
	// 10% of 105 is 10.5 cents off, rounded down to 10 => 95 charged.
	if got := Total([]int{105}, PercentOff(10)); got != 95 {
		t.Errorf("PercentOff(10) on 105 = %d, want 95", got)
	}
}

func TestPercentOffClamps(t *testing.T) {
	if got := Total([]int{200}, PercentOff(150)); got != 0 {
		t.Errorf("PercentOff(150) = %d, want 0 (clamped to 100)", got)
	}
	if got := Total([]int{200}, PercentOff(-20)); got != 200 {
		t.Errorf("PercentOff(-20) = %d, want 200 (clamped to 0)", got)
	}
}

func TestFlatOff(t *testing.T) {
	if got := Total([]int{100, 250}, FlatOff(50)); got != 300 {
		t.Errorf("FlatOff(50) = %d, want 300", got)
	}
	if got := Total([]int{100, 250}, FlatOff(400)); got != 0 {
		t.Errorf("FlatOff(400) = %d, want 0, never negative", got)
	}
	if got := Total([]int{100}, FlatOff(-30)); got != 100 {
		t.Errorf("FlatOff(-30) = %d, want 100", got)
	}
}

func TestEmptyBasket(t *testing.T) {
	if got := Total(nil, PercentOff(50)); got != 0 {
		t.Errorf("Total(nil, _) = %d, want 0", got)
	}
}

func TestStrategyIsReusable(t *testing.T) {
	d := PercentOff(25)
	if a, b := Total([]int{400}, d), Total([]int{800}, d); a != 300 || b != 600 {
		t.Errorf("reused strategy = %d, %d, want 300, 600", a, b)
	}
}

func TestCustomStrategy(t *testing.T) {
	halfThenTen := func(cents int) int { return cents/2 - 10 }
	if got := Total([]int{100}, halfThenTen); got != 40 {
		t.Errorf("custom strategy = %d, want 40", got)
	}
}

func TestCustomStrategyResultIsFloored(t *testing.T) {
	negative := func(int) int { return -500 }
	if got := Total([]int{100}, negative); got != 0 {
		t.Errorf("Total = %d, want 0: the charged total is never negative", got)
	}
}
