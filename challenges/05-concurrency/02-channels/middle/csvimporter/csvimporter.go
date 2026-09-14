// Package csvimporter — Gopher Workplace challenge.
package csvimporter

// ImportRows parses a CSV upload with a pool of workers reading straight from
// the row stream, and reports the record IDs that parsed, sorted, plus how
// many rows were rejected. A workers value of zero or less means one worker.
// The import ends when rows is closed and drained.
//
// Examples:
//
//	rows: a,b,c workers 2, all parse    => [A B C], 0
//	rows: a,bad workers 2, bad rejected => [A],     1
//	rows: (none) workers 4              => nil,     0
func ImportRows(rows <-chan string, workers int, parse func(row string) (id string, ok bool)) (imported []string, rejected int) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
