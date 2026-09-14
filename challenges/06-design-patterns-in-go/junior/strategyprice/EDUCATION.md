# Pricing Strategies

## Intuition

`Total` should know how to add up a basket and nothing about campaigns. Once the
discount is a `func(int) int`, a campaign is data: it can be chosen at runtime,
stored in a table, or written inline by a test.

Two responsibilities stay with `Total` rather than the strategies: defaulting a
missing strategy, and enforcing that the charged amount is never negative. Those
are invariants of the *caller-facing* result, so a hand-written strategy cannot
violate them.

## Approach

1. `NoDiscount` returns its argument.
2. `PercentOff` clamps once at build time, then returns a closure computing
   `cents - cents*percent/100`.
3. `FlatOff` treats a negative amount as zero and floors the result.
4. `Total` sums, substitutes `NoDiscount` for nil, applies, and floors at zero.

## Solution

```go
func NoDiscount(cents int) int { return cents }

func PercentOff(percent int) Discount {
	percent = min(max(percent, 0), 100)
	return func(cents int) int {
		return cents - cents*percent/100
	}
}

func FlatOff(cents int) Discount {
	off := max(cents, 0)
	return func(subtotal int) int {
		return max(subtotal-off, 0)
	}
}

func Total(items []int, d Discount) int {
	sum := 0
	for _, p := range items {
		sum += p
	}
	if d == nil {
		d = NoDiscount
	}
	return max(d(sum), 0)
}
```

## Walkthrough

`Total([105], PercentOff(10))`: the subtotal is 105, the discount is
`105*10/100 = 10` (integer division truncates 10.5), so 95 is charged. Computing
`105 * 90 / 100 = 94` instead would round the *charge* down rather than the
discount — a cent the customer would notice and the test catches.

`PercentOff(150)` clamps to 100 when the strategy is built, so the clamp is paid
once rather than per basket.

## Pitfalls

- `cents * (100 - percent) / 100`, which rounds the charge down instead of the discount.
- Using floats for money and picking up `0.1 + 0.2` style error.
- Clamping inside the returned closure — correct, but it re-checks on every call.
- Letting `FlatOff` return a negative charge and relying on `Total` to fix it: the
  strategy is exported and callable on its own.
- Skipping the floor in `Total` because "our strategies never go negative" — the
  custom-strategy test says otherwise.
- Reintroducing the `switch` inside `Total` to special-case known campaigns.
