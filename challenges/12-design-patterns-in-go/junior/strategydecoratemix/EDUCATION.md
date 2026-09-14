# Rules, and Rules About Rules

## Intuition

Both patterns are built from the same material here: a function value that
satisfies `Pricer`. A strategy is one that computes a price from nothing but its
captured configuration; a decorator is one that captures *another* `Pricer` and
calls it.

That is why they compose so freely. A decorated pricer is still a `Pricer`, so it
can be decorated again, stored in the same field, and passed to code that has
never heard of decorators.

The only thing that needs stating out loud is composition order, because wrapping
is not commutative: a cap outside a minimum and a minimum outside a cap disagree
whenever both would fire.

## Approach

1. `Flat`: `PricerFunc(func(qty int) int { return unit * qty })`.
2. `Bulk`: pick the unit price with a comparison against `threshold`, then
   multiply — the discount applies to the whole order.
3. `WithMinimum`: return a `Decorator` — a function taking `p` and returning a
   `PricerFunc` that calls `p.Price(qty)`, returns 0 for `qty <= 0`, and otherwise
   raises the result to `min`.
4. `WithCap`: same shape, lowering to `max`.
5. `WithCounter`: increment through the pointer, then delegate.
6. `Wrap`: start at `p` and apply the decorators from **last to first**, so the
   first one ends up outermost.

## Solution

```go
func Flat(unit int) Pricer {
	return PricerFunc(func(qty int) int { return unit * qty })
}

func Bulk(unit, bulkUnit, threshold int) Pricer {
	return PricerFunc(func(qty int) int {
		if qty >= threshold {
			return bulkUnit * qty
		}
		return unit * qty
	})
}

func WithMinimum(min int) Decorator {
	return func(p Pricer) Pricer {
		return PricerFunc(func(qty int) int {
			if qty <= 0 {
				return 0
			}
			if price := p.Price(qty); price > min {
				return price
			}
			return min
		})
	}
}

func WithCap(max int) Decorator {
	return func(p Pricer) Pricer {
		return PricerFunc(func(qty int) int {
			if price := p.Price(qty); price < max {
				return price
			}
			return max
		})
	}
}

func WithCounter(calls *int) Decorator {
	return func(p Pricer) Pricer {
		return PricerFunc(func(qty int) int {
			*calls++
			return p.Price(qty)
		})
	}
}

func Wrap(p Pricer, decorators ...Decorator) Pricer {
	for i := len(decorators) - 1; i >= 0; i-- {
		if decorators[i] != nil {
			p = decorators[i](p)
		}
	}
	return p
}
```

## Walkthrough

`Wrap(Flat(100), WithMinimum(800), WithCap(500))` builds from the inside out:
`Flat` first, then the cap around it, then the minimum around that. A `Price(9)`
call therefore enters the minimum, which asks the cap, which asks `Flat` for 900
and lowers it to 500 — and then the minimum raises 500 to 800. Reverse the list
and the answer is 500. Neither is wrong; only one is documented.

The reverse loop in `Wrap` is the part worth remembering. Reading the list
forwards and wrapping as you go puts the *last* decorator outermost, which reads
backwards at every call site.

`TestWrappingTwiceIsIndependent` shows that decoration is non-destructive: `base`
still prices 900 after `capped` has been built from it, because the decorator holds
a reference rather than modifying anything.

`TestMinimumDoesNotChargeForNothing` is the reminder that a decorator carries
business rules of its own. "A minimum charge does not apply to an empty order" is
not a special case bolted on; it is what the rule means.

## Pitfalls

- Applying `Bulk`'s discount only to the items past the threshold: a different
  (also common) pricing rule, and not this one.
- `>` instead of `>=` at the threshold, so an order of exactly ten misses the
  discount.
- Wrapping forwards in `Wrap`, making the last decorator outermost.
- Letting a minimum apply to `qty == 0`, charging customers for empty carts.
- A decorator that computes the wrapped price and forgets to return it when no
  adjustment applies.
- Mutating the wrapped pricer instead of returning a new one — decorators add
  behaviour, they do not edit their subject.
- Capturing the loop variable incorrectly when composing in a loop; in Go 1.22+
  the per-iteration variable makes this safe, but the habit of passing it
  explicitly is worth keeping in older code.
