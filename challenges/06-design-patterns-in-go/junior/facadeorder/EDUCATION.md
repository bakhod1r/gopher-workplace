# Checkout Behind One Call

## Intuition

A facade is not clever code. It is one method that knows the right sequence of
calls into subsystems that do not know about each other. The value it adds is
that the sequence exists exactly once, so it can only be wrong in one place.

The second half is the wiring: three subsystems only look like one system because
`New` gives them the same `*Journal`. Give each its own and the facade still
compiles, still calls everything, and still produces three separate logs.

## Approach

1. `New` allocates one `Journal`.
2. It builds each subsystem with that pointer and stores all four on the `Store`.
3. `PlaceOrder` calls reserve, charge, schedule — in that order, nothing else.

## Solution

```go
func New() *Store {
	j := &Journal{}
	return &Store{
		journal:   j,
		inventory: &Inventory{J: j},
		payment:   &Payment{J: j},
		shipping:  &Shipping{J: j},
	}
}

func (s *Store) PlaceOrder(sku string, qty, cents int, addr string) {
	s.inventory.Reserve(sku, qty)
	s.payment.Charge(cents)
	s.shipping.Schedule(sku, addr)
}
```

## Walkthrough

`s.PlaceOrder("kb-01", 2, 4500, "12 Main St")` appends
`inventory: reserve kb-01 x2` through the inventory's pointer, then
`payment: charge 4500` through the payment's — the *same* underlying journal, so
the entries interleave in call order. `Steps()` reads that one slice back.

Because the journal lives on the `Store` and not in a package-level variable, a
second `New()` starts empty, and a second `PlaceOrder` on the same store simply
appends after the first.

## Pitfalls

- Building each subsystem with its own `&Journal{}`: every subsystem logs, and
  the facade's journal stays empty.
- Storing the journal by value (`journal Journal`) and handing subsystems
  `&s.journal` copies — copying the `Store` then silently forks the log.
- Reordering the calls "because it reads better": the order *is* the contract.
- Making the subsystem fields exported and letting callers use them directly,
  which is the duplication the facade exists to remove.
- A value receiver on `PlaceOrder`, so the appends land on a copy of the store.
- Returning `[]string` from `PlaceOrder` instead of recording, which changes the
  signature the tests use.
