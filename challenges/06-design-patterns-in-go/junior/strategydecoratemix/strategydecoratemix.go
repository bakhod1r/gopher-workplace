// Package strategydecoratemix — Gopher Workplace challenge.
package strategydecoratemix

// Pricer prices an order of qty items, in cents.
//
// It is the strategy interface: how a price is calculated varies per customer,
// per campaign, per experiment, and the code that charges a card must not know
// which rule it is holding.
type Pricer interface {
	Price(qty int) int
}

// PricerFunc adapts a plain function to Pricer.
type PricerFunc func(qty int) int

// Price implements Pricer.
func (f PricerFunc) Price(qty int) int { return f(qty) }

// Decorator wraps a Pricer in another Pricer. A decorator adds behaviour —
// a floor, a ceiling, a counter — without the wrapped strategy knowing, and
// without either of them being edited to accommodate the other.
type Decorator func(Pricer) Pricer

// Flat prices every item at unit cents.
//
// Examples:
//
//	Flat(250).Price(4)  => 1000
//	Flat(250).Price(0)  => 0
func Flat(unit int) Pricer {
	// TODO(candidate): return a strategy charging unit per item.
	panic("not implemented")
}

// Bulk prices items at unit cents each, but charges bulkUnit for every item once
// the order reaches threshold items. The discount applies to the whole order,
// not just the items past the threshold.
//
// Examples:
//
//	Bulk(250, 200, 10).Price(9)   => 2250
//	Bulk(250, 200, 10).Price(10)  => 2000
func Bulk(unit, bulkUnit, threshold int) Pricer {
	// TODO(candidate): return a strategy that switches unit price at threshold.
	panic("not implemented")
}

// WithMinimum wraps p so that a non-empty order never costs less than min. An
// order of zero items still costs nothing — a minimum charge applies to orders,
// not to the absence of one.
//
// Examples:
//
//	WithMinimum(500)(Flat(100)).Price(2)  => 500
//	WithMinimum(500)(Flat(100)).Price(9)  => 900
//	WithMinimum(500)(Flat(100)).Price(0)  => 0
func WithMinimum(min int) Decorator {
	// TODO(candidate): return a decorator applying a floor to non-empty orders.
	panic("not implemented")
}

// WithCap wraps p so the price never exceeds max.
//
// Examples:
//
//	WithCap(1000)(Flat(250)).Price(10)  => 1000
//	WithCap(1000)(Flat(250)).Price(2)   => 500
func WithCap(max int) Decorator {
	// TODO(candidate): return a decorator applying a ceiling.
	panic("not implemented")
}

// WithCounter wraps p so that every call increments *calls. It is the shape a
// metric, a log line or a trace span takes: behaviour added around the strategy
// that the strategy cannot see.
//
// Examples:
//
//	var n int
//	WithCounter(&n)(Flat(100)).Price(1)  => 100, and n == 1
func WithCounter(calls *int) Decorator {
	// TODO(candidate): return a decorator counting calls.
	panic("not implemented")
}

// Wrap applies decorators to p, **outermost first**: the first decorator in the
// list is the one a caller's Price call reaches first, and the strategy is at the
// bottom.
//
// A nil decorator is skipped. Wrap with no decorators returns p unchanged.
//
// Examples:
//
//	Wrap(Flat(100), WithCap(500), WithMinimum(200)).Price(9)
//	  // minimum applies first (900 → 900), then the cap (900 → 500)
//	  => 500
func Wrap(p Pricer, decorators ...Decorator) Pricer {
	// TODO(candidate): compose the decorators so the first one is outermost.
	panic("not implemented")
}
