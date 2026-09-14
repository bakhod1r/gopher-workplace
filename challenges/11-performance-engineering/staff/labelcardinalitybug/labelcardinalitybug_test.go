package labelcardinalitybug

import (
	"strconv"
	"testing"
	"time"
)

func sum(m map[string]int64) int64 {
	var t int64
	for _, v := range m {
		t += v
	}
	return t
}

func TestAggregateEmpty(t *testing.T) {
	if got := Aggregate(nil); len(got) != 0 {
		t.Errorf("Aggregate = %v, want an empty map", got)
	}
}

func TestAggregateSumsPerLabel(t *testing.T) {
	got := Aggregate([]Sample{{"a", 1}, {"b", 2}, {"a", 3}})
	if got["a"] != 4 || got["b"] != 2 || len(got) != 2 {
		t.Errorf("Aggregate = %v, want map[a:4 b:2]", got)
	}
}

func TestAggregateKeepsLabelsUnderTheBudget(t *testing.T) {
	in := make([]Sample, MaxSeries)
	for i := range in {
		in[i] = Sample{"route" + strconv.Itoa(i), 1}
	}
	got := Aggregate(in)
	if len(got) != MaxSeries {
		t.Errorf("len = %d, want %d — labels under the budget keep their own series", len(got), MaxSeries)
	}
	if _, ok := got[Other]; ok {
		t.Errorf("Aggregate = %v, want no %q series", got, Other)
	}
}

func TestAggregateFoldsLabelsPastTheBudget(t *testing.T) {
	in := make([]Sample, 0, MaxSeries+3)
	for i := 0; i < MaxSeries; i++ {
		in = append(in, Sample{"route" + strconv.Itoa(i), 1})
	}
	for i := 0; i < 3; i++ {
		in = append(in, Sample{"id-" + strconv.Itoa(i), 5})
	}
	got := Aggregate(in)
	if len(got) != MaxSeries+1 {
		t.Errorf("len = %d, want %d — label values past the budget share one series", len(got), MaxSeries+1)
	}
	if got[Other] != 15 {
		t.Errorf("%s = %d, want 15 — folded values must still be counted", Other, got[Other])
	}
	if sum(got) != int64(MaxSeries)+15 {
		t.Errorf("sum = %d, want %d — folding must not drop values", sum(got), int64(MaxSeries)+15)
	}
}

func TestAggregateStaysBoundedUnderUnboundedLabels(t *testing.T) {
	const n = 500000
	in := make([]Sample, n)
	for i := range in {
		in[i] = Sample{"req-" + strconv.Itoa(i), 1}
	}
	done := make(chan map[string]int64, 1)
	go func() { done <- Aggregate(in) }()
	select {
	case got := <-done:
		if len(got) > MaxSeries+1 {
			t.Errorf("len = %d, want at most %d — one series per request id is how a metrics backend dies", len(got), MaxSeries+1)
		}
		if sum(got) != n {
			t.Errorf("sum = %d, want %d", sum(got), n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Aggregate did not finish %d samples in 3s", n)
	}
}

func TestAggregateAllocatesWithinTheBudget(t *testing.T) {
	in := make([]Sample, 2000)
	for i := range in {
		in[i] = Sample{"req-" + strconv.Itoa(i), 1}
	}
	if got := testing.AllocsPerRun(10, func() { Aggregate(in) }); got > 12 {
		t.Errorf("AllocsPerRun = %v, want at most 12 — the map must not grow with the number of distinct labels", got)
	}
}
