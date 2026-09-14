package blockprofscalebug

import "testing"

func TestScaleAppliesTheRateOnce(t *testing.T) {
	got := Scale([]Record{{Site: "a", Count: 2, Nanos: 500, Cycles: 700}}, 100)
	want := Record{Site: "a", Count: 200, Nanos: 50000, Cycles: 70000}
	if len(got) != 1 || got[0] != want {
		t.Errorf("Scale = %v, want [%v]", got, want)
	}
}

func TestScaleKeepsCyclesInStepWithNanos(t *testing.T) {
	got := Scale([]Record{{Site: "a", Count: 1, Nanos: 40, Cycles: 40}}, 50)
	if got[0].Cycles != got[0].Nanos {
		t.Errorf("Cycles = %d, Nanos = %d — equal sampled quantities must scale by the same factor", got[0].Cycles, got[0].Nanos)
	}
}

func TestScaleRateOfOneIsIdentity(t *testing.T) {
	in := []Record{{Site: "a", Count: 3, Nanos: 9, Cycles: 27}}
	got := Scale(in, 1)
	if got[0] != in[0] {
		t.Errorf("Scale = %v, want %v", got[0], in[0])
	}
}

func TestScaleLeavesTheInputAlone(t *testing.T) {
	in := []Record{{Site: "a", Count: 1, Nanos: 2, Cycles: 3}}
	Scale(in, 10)
	if (in[0] != Record{Site: "a", Count: 1, Nanos: 2, Cycles: 3}) {
		t.Errorf("input mutated: %v", in[0])
	}
}

func TestScaleEmpty(t *testing.T) {
	if got := Scale(nil, 10); len(got) != 0 {
		t.Errorf("Scale = %v, want empty", got)
	}
}

func TestScaleAllocatesOnce(t *testing.T) {
	in := make([]Record, 4096)
	for i := range in {
		in[i] = Record{Site: "s", Count: 1, Nanos: int64(i), Cycles: int64(i)}
	}
	if got := testing.AllocsPerRun(20, func() { _ = Scale(in, 100) }); got != 1 {
		t.Errorf("AllocsPerRun = %v, want 1 — scaling must build one output slice and no per-record garbage", got)
	}
}
