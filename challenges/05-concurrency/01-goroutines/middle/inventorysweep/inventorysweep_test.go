package inventorysweep

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// counter reports the stock in a bin: the length of the bin label.
func counter(calls *int64) func(string, string) int {
	return func(warehouse, bin string) int {
		atomic.AddInt64(calls, 1)
		return len(bin)
	}
}

func TestSweepWarehouses(t *testing.T) {
	cases := []struct {
		name       string
		warehouses []Warehouse
		want       map[string]int
	}{
		{"one_warehouse", []Warehouse{{"ams", []string{"A1", "A2"}}}, map[string]int{"ams": 4}},
		{"two_warehouses", []Warehouse{{"ams", []string{"A1"}}, {"ber", []string{"B12", "B3"}}},
			map[string]int{"ams": 2, "ber": 5}},
		{"duplicate_names_summed", []Warehouse{{"ams", []string{"A1"}}, {"ams", []string{"A234"}}},
			map[string]int{"ams": 6}},
		{"empty_warehouse", []Warehouse{{"ams", nil}}, map[string]int{"ams": 0}},
		{"many_bins", []Warehouse{{"ams", func() []string {
			out := make([]string, 100)
			for i := range out {
				out[i] = "XY"
			}
			return out
		}()}}, map[string]int{"ams": 200}},
		{"no_warehouses", nil, map[string]int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := SweepWarehouses(tc.warehouses, counter(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("SweepWarehouses(%v) = %v, want %v", tc.warehouses, got, tc.want)
			}
			var want int64
			for _, w := range tc.warehouses {
				want += int64(len(w.Bins))
			}
			if calls != want {
				t.Errorf("count called %d times, want %d", calls, want)
			}
		})
	}
}
