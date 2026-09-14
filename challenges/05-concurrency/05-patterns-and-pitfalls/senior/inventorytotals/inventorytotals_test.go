package inventorytotals

import (
	"reflect"
	"strconv"
	"testing"
)

func weigh(c StockCount) int { return c.OnHand }

func counts(pairs ...any) []StockCount {
	out := make([]StockCount, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, StockCount{SKU: pairs[i].(string), OnHand: pairs[i+1].(int)})
	}
	return out
}

func TestTotalStock(t *testing.T) {
	cases := []struct {
		name        string
		counts      []StockCount
		workers     int
		wantTotals  Totals
		wantEmpties []string
	}{
		{"two_lines", counts("a", 2, "b", 3), 2, Totals{Lines: 2, Units: 5}, []string{}},
		{"empty_shelf", counts("a", 0), 2, Totals{Lines: 1, Units: 0}, []string{"a"}},
		{"mixed", counts("a", 4, "b", 0, "c", 1), 3, Totals{Lines: 3, Units: 5}, []string{"b"}},
		{"single_worker", counts("a", 1, "b", 1), 1, Totals{Lines: 2, Units: 2}, []string{}},
		{"worker_count_floored", counts("a", 7), 0, Totals{Lines: 1, Units: 7}, []string{}},
		{"nothing_counted", nil, 2, Totals{}, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotTotals, gotEmpties := TotalStock(tc.counts, tc.workers, weigh)
			if gotTotals != tc.wantTotals {
				t.Errorf("TotalStock() totals = %+v, want %+v", gotTotals, tc.wantTotals)
			}
			if !reflect.DeepEqual(gotEmpties, tc.wantEmpties) {
				t.Errorf("TotalStock() empties = %v, want %v", gotEmpties, tc.wantEmpties)
			}
		})
	}
}

// TestTotalStockCountsEveryLine is the load case: with thousands of lines and
// eight workers an unguarded accumulator loses updates, and the race detector
// reports the write itself.
func TestTotalStockCountsEveryLine(t *testing.T) {
	const n = 4000

	lines := make([]StockCount, n)
	wantUnits := 0
	for i := range lines {
		lines[i] = StockCount{SKU: "sku-" + strconv.Itoa(i), OnHand: 3}
		wantUnits += 3
	}

	got, empties := TotalStock(lines, 8, weigh)
	if len(empties) != 0 {
		t.Fatalf("empties = %v, want none", empties)
	}
	if got.Lines != n {
		t.Errorf("Lines = %d, want %d — concurrent increments were lost", got.Lines, n)
	}
	if got.Units != wantUnits {
		t.Errorf("Units = %d, want %d — concurrent additions were lost", got.Units, wantUnits)
	}
}
