# Pricing Strategies

**Level:** junior  
**Topic:** 12-design-patterns-in-go — strategy

## Context

Checkout had a `switch` over promo kinds inside the total calculation, and every
new campaign meant editing that switch. Making the discount a value passed to
`Total` moves campaigns out of the calculator: the caller picks one, `Total` just
applies it.

## Task

Implement the stub(s) in [strategyprice.go](strategyprice.go):

1. Implement `NoDiscount`, and the strategy factories `PercentOff` and `FlatOff`.
2. `PercentOff` rounds the **discount** down to whole cents and clamps its percent
   into `0..100`; `FlatOff` never charges below zero and ignores a negative amount.
3. Implement `Total`: sum the items, apply the strategy (`nil` means `NoDiscount`),
   and never return a negative total — including when a custom strategy returns one.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Total([100, 250], PercentOff(10))
Output: 315
```

**Example 2:**

```
Input:  Total([105], PercentOff(10))
Output: 95        // 10.5 cents off rounds down to 10
```

**Example 3:**

```
Input:  Total([100, 250], FlatOff(400))
Output: 0         // never negative
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | A `switch` over kinds becomes a value the caller supplies; adding a campaign adds no code to `Total`. |
| 2 | **Closures as strategies** | `PercentOff(10)` captures its percent and returns the strategy — a factory for behaviour. |
| 3 | **Function types** | `Discount` names the shape, so a plain func literal is a valid campaign. |
| 4 | **Integer arithmetic** | Money is cents; `cents * percent / 100` truncates, which is exactly the rounding rule here. |
| 5 | **Defensive boundaries** | `Total` owns the invariant "never negative", so a badly behaved strategy cannot break the caller. |

## Hint

Clamp the percent when the strategy is **built**, not on every call.

## Validate

```bash
make verify
```
