package mergesamplescalebug

import (
	"strconv"
	"testing"
)

func build(pairs map[string]int64) *Profile {
	p := NewProfile()
	for s, n := range pairs {
		p.Add(s, n)
	}
	return p
}

func TestMergeDisjointProfiles(t *testing.T) {
	a := build(map[string]int64{"x": 3})
	b := build(map[string]int64{"y": 4})
	m := Merge(a, b)
	if m.Samples["x"] != 3 || m.Samples["y"] != 4 {
		t.Errorf("merged = %v, want {x:3 y:4}", m.Samples)
	}
	if m.Total() != 7 {
		t.Errorf("Total = %d, want 7", m.Total())
	}
}

func TestMergeDoesNotMutateInputs(t *testing.T) {
	a := build(map[string]int64{"x": 3})
	b := build(map[string]int64{"x": 4})
	Merge(a, b)
	if a.Samples["x"] != 3 || b.Samples["x"] != 4 {
		t.Errorf("inputs after Merge = %d, %d, want 3, 4", a.Samples["x"], b.Samples["x"])
	}
}

func TestMergeAddsOverlappingStacks(t *testing.T) {
	a := build(map[string]int64{"main;work": 3})
	b := build(map[string]int64{"main;work": 4})
	m := Merge(a, b)
	if m.Samples["main;work"] != 7 {
		t.Errorf("merged[main;work] = %d, want 7 — the second profile's samples replaced the first instead of adding to them", m.Samples["main;work"])
	}
}

func TestMergeAllFoldsEveryProfile(t *testing.T) {
	ps := []*Profile{
		build(map[string]int64{"a": 1, "b": 2}),
		build(map[string]int64{"a": 10}),
		build(map[string]int64{"a": 100, "b": 5}),
	}
	m := MergeAll(ps)
	if m.Samples["a"] != 111 {
		t.Errorf("merged[a] = %d, want 111 — samples were lost across the fold", m.Samples["a"])
	}
	if m.Total() != 118 {
		t.Errorf("Total = %d, want 118", m.Total())
	}
}

func TestMergeAtScalePreservesEverySample(t *testing.T) {
	const n = 100_000
	a, b := NewProfile(), NewProfile()
	var want int64
	for i := 0; i < n; i++ {
		// Heavy overlap: both profiles cover the same 1000 stacks.
		s := "stack-" + strconv.Itoa(i%1000)
		a.Add(s, int64(i%7)+1)
		b.Add(s, int64(i%5)+1)
		want += int64(i%7) + 1 + int64(i%5) + 1
	}
	m := Merge(a, b)
	if len(m.Samples) != 1000 {
		t.Errorf("merged stacks = %d, want 1000", len(m.Samples))
	}
	if m.Total() != want {
		t.Errorf("Total = %d, want %d — %d samples were dropped where the two profiles share a stack", m.Total(), want, want-m.Total())
	}
	if m.Total() != a.Total()+b.Total() {
		t.Errorf("Total = %d, want a.Total()+b.Total() = %d", m.Total(), a.Total()+b.Total())
	}
}

func TestHottestAtScale(t *testing.T) {
	a, b := NewProfile(), NewProfile()
	for i := 0; i < 50_000; i++ {
		a.Add("cold-"+strconv.Itoa(i%100), 1)
		b.Add("cold-"+strconv.Itoa(i%100), 1)
	}
	a.Add("hot", 900)
	b.Add("hot", 900)
	top := Merge(a, b).Hottest(1)
	if len(top) != 1 || top[0].Stack != "hot" || top[0].Samples != 1800 {
		t.Errorf("Hottest(1) = %v, want [{hot 1800}] — the overlapping hot stack lost one profile's samples", top)
	}
}
