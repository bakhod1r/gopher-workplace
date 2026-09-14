package appendcap

import "testing"

func TestCapAfterAppendsEmpty(t *testing.T) {
	if got := CapAfterAppends(0); got != 0 {
		t.Errorf("CapAfterAppends(0) = %d, want 0", got)
	}
	if got := CapAfterAppends(-5); got != 0 {
		t.Errorf("CapAfterAppends(-5) = %d, want 0", got)
	}
}

func TestCapAfterAppendsSingle(t *testing.T) {
	if got := CapAfterAppends(1); got != 1 {
		t.Errorf("CapAfterAppends(1) = %d, want 1", got)
	}
}

func TestCapAfterAppendsMatchesAppend(t *testing.T) {
	for _, n := range []int{2, 3, 5, 8, 17, 64, 100} {
		var s []int
		for i := 0; i < n; i++ {
			s = append(s, i)
		}
		if got := CapAfterAppends(n); got != cap(s) {
			t.Errorf("CapAfterAppends(%d) = %d, want %d", n, got, cap(s))
		}
	}
}

func TestCapAfterAppendsIsNonDecreasing(t *testing.T) {
	prev := 0
	for n := 0; n <= 64; n++ {
		got := CapAfterAppends(n)
		if got < n {
			t.Fatalf("CapAfterAppends(%d) = %d, want at least %d", n, got, n)
		}
		if got < prev {
			t.Fatalf("CapAfterAppends(%d) = %d, less than previous %d", n, got, prev)
		}
		prev = got
	}
}

func TestCapAfterAppendsGrowsInSteps(t *testing.T) {
	seen := map[int]bool{}
	for n := 1; n <= 64; n++ {
		seen[CapAfterAppends(n)] = true
	}
	if len(seen) >= 64 {
		t.Errorf("got %d distinct capacities over 64 lengths, want growth in steps", len(seen))
	}
}
