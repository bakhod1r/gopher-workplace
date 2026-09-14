// Package latencyunitbug — Gopher Workplace challenge.
package latencyunitbug

import "fmt"

// Millis converts a nanosecond duration to milliseconds.
//
// Examples:
//
//	Millis(1_500_000) => 1.5
func Millis(ns int64) float64 {
	// CHANGE CODE BELOW THIS LINE
	return float64(ns) / 1_000_000_000
	// CHANGE CODE ABOVE THIS LINE
}

// Format renders a nanosecond duration as milliseconds with two decimals,
// e.g. "1.50ms".
//
// Examples:
//
//	Format(1_500_000) => "1.50ms"
func Format(ns int64) string {
	return fmt.Sprintf("%.2fms", Millis(ns))
}

// OverBudget reports whether a duration exceeds a budget expressed in
// milliseconds. The limit is inclusive.
//
// Examples:
//
//	OverBudget(2_000_000, 1) => true
func OverBudget(ns int64, budgetMs float64) bool {
	return Millis(ns) > budgetMs
}
