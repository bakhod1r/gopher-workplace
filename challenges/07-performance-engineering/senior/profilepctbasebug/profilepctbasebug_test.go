package profilepctbasebug

import (
	"math"
	"testing"
)

func near(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

func TestPercentagesAreSharesOfTheTotal(t *testing.T) {
	got := Percentages(map[string]int64{"a": 3, "b": 1})
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2", len(got))
	}
	if got[0].Func != "a" || !near(got[0].Pct, 75) {
		t.Errorf("row 0 = %+v, want a at 75%%", got[0])
	}
	if got[1].Func != "b" || !near(got[1].Pct, 25) {
		t.Errorf("row 1 = %+v, want b at 25%%", got[1])
	}
}

func TestPercentagesSumTo100(t *testing.T) {
	rows := Percentages(map[string]int64{"a": 50, "b": 30, "c": 20})
	sum := 0.0
	for _, r := range rows {
		sum += r.Pct
	}
	if !near(sum, 100) {
		t.Errorf("shares sum to %v, want 100", sum)
	}
}

func TestSingleFunctionIsAllOfTheProfile(t *testing.T) {
	rows := Percentages(map[string]int64{"only": 42})
	if len(rows) != 1 || !near(rows[0].Pct, 100) {
		t.Errorf("rows = %+v, want one row at 100%%", rows)
	}
}

func TestManySmallFunctions(t *testing.T) {
	flat := map[string]int64{}
	for i := 0; i < 10; i++ {
		flat[string(rune('a'+i))] = 1
	}
	rows := Percentages(flat)
	for _, r := range rows {
		if !near(r.Pct, 10) {
			t.Fatalf("row %+v, want 10%% each — a flat profile of ten equal functions", r)
		}
	}
}

func TestPercentagesDropsJunk(t *testing.T) {
	rows := Percentages(map[string]int64{"a": 0, "b": -5})
	if rows == nil || len(rows) != 0 {
		t.Errorf("rows = %+v, want empty non-nil slice", rows)
	}
}
