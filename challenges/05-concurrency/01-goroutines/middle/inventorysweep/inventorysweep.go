// Package inventorysweep — Gopher Workplace challenge.
package inventorysweep

// Warehouse is one distribution centre and the storage bins inside it.
type Warehouse struct {
	Name string
	Bins []string
}

// SweepWarehouses counts stock across every warehouse — one goroutine per
// warehouse, and inside it one goroutine per bin — and returns the total per
// warehouse name. Two entries with the same name are summed, because the sweep
// reports by site, not by row.
//
// Examples:
//
//	SweepWarehouses([]Warehouse{{"ams", []string{"A1", "A2"}}}, count)  => map[ams:5]
//	SweepWarehouses([]Warehouse{{"ams", nil}}, count)                   => map[ams:0]
//	SweepWarehouses(nil, count)                                         => map[]
func SweepWarehouses(warehouses []Warehouse, count func(warehouse, bin string) int) map[string]int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
