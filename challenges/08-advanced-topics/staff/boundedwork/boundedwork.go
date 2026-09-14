// Package boundedwork — Gopher Workplace challenge.
package boundedwork

import "sync"

// Run executes every task, with at most limit of them running
// concurrently.
//
// It returns only after all tasks have finished. A limit below 1 is treated
// as 1; a nil task is skipped.
//
// Examples:
//
//	Run(tasks, 4) runs all tasks, never more than 4 at a time
func Run(tasks []func(), limit int) {
	panic("not implemented")
}
