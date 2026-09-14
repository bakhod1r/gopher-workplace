package strategydecoratemix

import "testing"

func TestFlat(t *testing.T) {
	p := Flat(250)

	if got := p.Price(4); got != 1000 {
		t.Errorf("Price(4) = %d, want 1000", got)
	}
	if got := p.Price(0); got != 0 {
		t.Errorf("Price(0) = %d, want 0", got)
	}
}

func TestBulkBelowThreshold(t *testing.T) {
	if got := Bulk(250, 200, 10).Price(9); got != 2250 {
		t.Errorf("Price(9) = %d, want 2250", got)
	}
}

func TestBulkAtThreshold(t *testing.T) {
	if got := Bulk(250, 200, 10).Price(10); got != 2000 {
		t.Errorf("Price(10) = %d, want 2000: the discount covers the whole order", got)
	}
}

func TestBulkAboveThreshold(t *testing.T) {
	if got := Bulk(250, 200, 10).Price(20); got != 4000 {
		t.Errorf("Price(20) = %d, want 4000", got)
	}
}

func TestStrategiesAreInterchangeable(t *testing.T) {
	// The caller holds a Pricer and does not care which rule it is.
	charge := func(p Pricer) int { return p.Price(10) }

	if got := charge(Flat(250)); got != 2500 {
		t.Errorf("flat = %d, want 2500", got)
	}
	if got := charge(Bulk(250, 200, 10)); got != 2000 {
		t.Errorf("bulk = %d, want 2000", got)
	}
	if got := charge(PricerFunc(func(int) int { return 1 })); got != 1 {
		t.Errorf("custom = %d, want 1", got)
	}
}

func TestWithMinimum(t *testing.T) {
	p := WithMinimum(500)(Flat(100))

	if got := p.Price(2); got != 500 {
		t.Errorf("Price(2) = %d, want 500", got)
	}
	if got := p.Price(9); got != 900 {
		t.Errorf("Price(9) = %d, want 900", got)
	}
}

func TestMinimumDoesNotChargeForNothing(t *testing.T) {
	if got := WithMinimum(500)(Flat(100)).Price(0); got != 0 {
		t.Errorf("Price(0) = %d, want 0: an empty order is not an order", got)
	}
}

func TestWithCap(t *testing.T) {
	p := WithCap(1000)(Flat(250))

	if got := p.Price(10); got != 1000 {
		t.Errorf("Price(10) = %d, want 1000", got)
	}
	if got := p.Price(2); got != 500 {
		t.Errorf("Price(2) = %d, want 500", got)
	}
}

func TestWithCounter(t *testing.T) {
	var calls int
	p := WithCounter(&calls)(Flat(100))

	if got := p.Price(3); got != 300 {
		t.Errorf("Price(3) = %d, want 300: a counter must not change the price", got)
	}
	p.Price(1)

	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
}

func TestDecoratorsWrapAnyStrategy(t *testing.T) {
	p := WithCap(1000)(Bulk(250, 200, 10))

	if got := p.Price(10); got != 1000 {
		t.Errorf("Price(10) = %d, want 1000", got)
	}
}

func TestWrapNoDecorators(t *testing.T) {
	base := Flat(100)

	if got := Wrap(base).Price(3); got != 300 {
		t.Errorf("Price(3) = %d, want 300", got)
	}
}

func TestWrapOrderIsOutermostFirst(t *testing.T) {
	// Minimum then cap: 900 → 900 → 500.
	capFirst := Wrap(Flat(100), WithCap(500), WithMinimum(200))
	if got := capFirst.Price(9); got != 500 {
		t.Errorf("Price(9) = %d, want 500", got)
	}

	// Cap then minimum: 900 → 500 → 500 is still 500, so use a case where the
	// order changes the answer: cap 500 inside, minimum 800 outside.
	minOutside := Wrap(Flat(100), WithMinimum(800), WithCap(500))
	if got := minOutside.Price(9); got != 800 {
		t.Errorf("Price(9) = %d, want 800: the first decorator is the outermost", got)
	}
}

func TestWrapSkipsNilDecorators(t *testing.T) {
	p := Wrap(Flat(100), nil, WithCap(500), nil)

	if got := p.Price(9); got != 500 {
		t.Errorf("Price(9) = %d, want 500", got)
	}
}

func TestWrapWithCounterSeesEveryCall(t *testing.T) {
	var calls int
	p := Wrap(Flat(100), WithCounter(&calls), WithCap(500))

	p.Price(1)
	p.Price(9)

	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
}

func TestDecoratedPricerIsStillAPricer(t *testing.T) {
	var p Pricer = Wrap(Flat(100), WithCap(500))

	if got := p.Price(2); got != 200 {
		t.Errorf("Price(2) = %d, want 200", got)
	}
}

func TestWrappingTwiceIsIndependent(t *testing.T) {
	base := Flat(100)
	capped := Wrap(base, WithCap(500))

	if got := base.Price(9); got != 900 {
		t.Errorf("base = %d, want 900: wrapping must not change the original", got)
	}
	if got := capped.Price(9); got != 500 {
		t.Errorf("capped = %d, want 500", got)
	}
}
