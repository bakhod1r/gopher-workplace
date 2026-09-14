// Package strategyprice — Gopher Workplace challenge.
package strategyprice

// Discount is the pricing strategy: it maps a subtotal in cents to the amount
// actually charged, in cents.
type Discount func(cents int) int

// NoDiscount charges the subtotal unchanged.
func NoDiscount(cents int) int {
	// TODO(candidate): charge the full amount.
	panic("not implemented")
}

// PercentOff returns a strategy taking percent off the subtotal.
//
// The discount is rounded down to whole cents. A percent outside 0..100 is
// clamped into that range.
func PercentOff(percent int) Discount {
	// TODO(candidate): return the strategy.
	panic("not implemented")
}

// FlatOff returns a strategy taking off a fixed number of cents, never charging
// less than zero. A negative amount takes nothing off.
func FlatOff(cents int) Discount {
	// TODO(candidate): return the strategy.
	panic("not implemented")
}

// Total sums the item prices and charges the result through the strategy.
//
// A nil strategy means NoDiscount. The charged total is never negative.
//
// Examples:
//
//	Total([100, 250], nil)              => 350
//	Total([100, 250], PercentOff(10))   => 315
//	Total([100, 250], FlatOff(400))     => 0
func Total(items []int, d Discount) int {
	// TODO(candidate): sum, default the strategy, apply it, floor at zero.
	panic("not implemented")
}
