# Rules, and Rules About Rules

**Level:** junior  
**Topic:** 06-design-patterns-in-go — strategy + decorator

## Context

How an order is priced varies: a flat unit price, a bulk discount, whatever the
next campaign invents. That is a strategy — the code that charges a card holds a
`Pricer` and never asks which one.

Around those rules sit rules of another kind: never charge less than the minimum,
never charge more than the cap, count every call for the metrics. They apply to
*any* pricing rule, so they are decorators — wrappers that add behaviour without
the strategy or the caller knowing.

## Task

Implement the stubs in [strategydecoratemix.go](strategydecoratemix.go):

1. `Flat` — `unit` per item.
2. `Bulk` — `unit` per item, or `bulkUnit` per item for the **whole** order once
   it reaches `threshold` items.
3. `WithMinimum` — a floor for non-empty orders; zero items still cost 0.
4. `WithCap` — a ceiling.
5. `WithCounter` — increments `*calls` per call and changes nothing else.
6. `Wrap` — composes decorators **outermost first**, skipping nils; with no
   decorators it returns the pricer unchanged.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Bulk(250, 200, 10).Price(9)   /   Bulk(250, 200, 10).Price(10)
Output: 2250 / 2000
```

**Example 2:**

```
WithMinimum(500)(Flat(100)).Price(2)   /   .Price(0)
Output: 500 / 0
```

**Example 3:**

```
Wrap(Flat(100), WithMinimum(800), WithCap(500)).Price(9)
Output: 800 — the cap applies inside, the minimum outside
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | Interchangeable behaviour behind one interface; the caller depends on the interface, never on the variant. |
| 2 | **Decorator pattern** | A wrapper that satisfies the same interface as what it wraps, so decorated and undecorated are indistinguishable to a caller. |
| 3 | **Same interface, both patterns** | A decorator *is* a `Pricer`, which is what lets it be wrapped again, or handed anywhere a strategy goes. |
| 4 | **Composition order** | Wrapping is not commutative: minimum-then-cap and cap-then-minimum give different prices. The order has to be stated. |
| 5 | **Closures as objects** | `PricerFunc` plus a closure gives a strategy with state — the unit price — without declaring a type. |
| 6 | **Cross-cutting behaviour** | Counting, logging and tracing belong in decorators, not inside every strategy. |
| 7 | **Edge cases belong to the rule** | "A minimum charge does not apply to an empty order" is business logic, and it lives in the decorator that owns it. |

## Hint

To make the first decorator outermost, apply the list **backwards**: start from
the strategy and wrap from the last decorator to the first.

## Validate

```bash
make verify
```
