# Checkout Behind One Call

**Level:** junior  
**Topic:** 06-design-patterns-in-go — facade

## Context

Placing an order means touching three subsystems — inventory, payment, shipping —
in a fixed order. Every caller copied that sequence, and every caller eventually
got it wrong somewhere: a charge before the stock was held, a shipment for an
order that never paid. The sequence now lives in one place: a `Store` facade with
a single `PlaceOrder` method.

## Task

Implement the stub(s) in [facadeorder.go](facadeorder.go):

1. Implement `New`, which creates **one** `Journal` and wires it into all three
   subsystems, so every subsystem records into the same log.
2. Implement `PlaceOrder`, which calls the subsystems in the documented order:
   `Inventory.Reserve`, then `Payment.Charge`, then `Shipping.Schedule`.

Two `Store` values must be independent, and repeated orders append to the journal.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New().Steps()
Output: []
```

**Example 2:**

```
Input:  s := New(); s.PlaceOrder("kb-01", 2, 4500, "12 Main St"); s.Steps()
Output: ["inventory: reserve kb-01 x2",
         "payment: charge 4500",
         "shipping: schedule kb-01 to 12 Main St"]
```

**Example 3:**

```
Input:  s := New(); s.PlaceOrder("a", 1, 10, "one"); s.PlaceOrder("b", 3, 20, "two"); len(s.Steps())
Output: 6      // the second order continues the same journal
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | One entry point hides several subsystems and owns the order in which they are called. |
| 2 | **Composition** | The facade holds its subsystems as fields; it does not inherit from or extend them. |
| 3 | **Shared state via pointers** | Handing the same `*Journal` to three structs is what makes them write one combined log. |
| 4 | **Constructors** | `New` is the only place that knows how the parts are wired, so each call must build a fresh set. |
| 5 | **Methods on pointer receivers** | `PlaceOrder` mutates the store's subsystems, so the receiver must be `*Store`. |
| 6 | **Slices as ordered logs** | `append` preserves call order, which is what the tests assert on. |

## Hint

`New` allocates the journal once and passes the *same pointer* to each subsystem.

## Validate

```bash
make verify
```
