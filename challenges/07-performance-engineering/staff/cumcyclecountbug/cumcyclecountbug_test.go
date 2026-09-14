package cumcyclecountbug

import "testing"

func TestFlatStacks(t *testing.T) {
	got := Cumulative([]Sample{
		{Stack: []string{"leaf", "mid", "root"}, Nanos: 10},
		{Stack: []string{"other", "root"}, Nanos: 5},
	})
	want := map[string]int64{"leaf": 10, "mid": 10, "root": 15, "other": 5}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("Cumulative[%q] = %d, want %d", k, got[k], v)
		}
	}
}

func TestSelfTimeIsUnaffected(t *testing.T) {
	got := Self([]Sample{{Stack: []string{"f", "f", "f", "root"}, Nanos: 12}})
	if got["f"] != 12 {
		t.Errorf("Self[f] = %d, want 12", got["f"])
	}
}

func TestRecursiveStackCountsOnce(t *testing.T) {
	got := CumulativeOf([]Sample{{Stack: []string{"walk", "walk", "walk", "main"}, Nanos: 10}}, "walk")
	if got != 10 {
		t.Errorf("CumulativeOf(walk) = %d, want 10 — a function repeated on one stack was counted once per frame", got)
	}
}

func TestCumulativeNeverExceedsTotal(t *testing.T) {
	samples := []Sample{
		{Stack: []string{"rec", "rec", "rec", "rec", "main"}, Nanos: 100},
		{Stack: []string{"rec", "main"}, Nanos: 50},
	}
	total := TotalNanos(samples)
	for fn, v := range Cumulative(samples) {
		if v > total {
			t.Errorf("Cumulative[%q] = %d, exceeds the profile total %d — recursion inflated the cumulative time", fn, v, total)
		}
	}
}

func TestDeepRecursionAtScale(t *testing.T) {
	const samples, depth = 20000, 64
	prof := make([]Sample, 0, samples)
	for i := 0; i < samples; i++ {
		stack := make([]string, 0, depth+1)
		for d := 0; d < depth; d++ {
			stack = append(stack, "parse")
		}
		stack = append(stack, "main")
		prof = append(prof, Sample{Stack: stack, Nanos: 3})
	}
	want := int64(samples * 3)
	if got := CumulativeOf(prof, "parse"); got != want {
		t.Errorf("CumulativeOf(parse) = %d, want %d — %d recursive frames per stack multiplied the total", got, want, depth)
	}
}

func TestEmptyProfile(t *testing.T) {
	if len(Cumulative(nil)) != 0 {
		t.Errorf("Cumulative(nil) not empty")
	}
	if TotalNanos(nil) != 0 {
		t.Errorf("TotalNanos(nil) != 0")
	}
}
