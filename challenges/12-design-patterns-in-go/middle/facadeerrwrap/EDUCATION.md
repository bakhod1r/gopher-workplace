# Naming The Subsystem That Failed

## Intuition

A subsystem can only describe *what* went wrong. Only the facade knows *who* it
was talking to when it happened, because only the facade sees all of them. So the
facade owes the caller exactly one piece of information the subsystem cannot
supply: the name.

Adding it must not cost anything. `%w` keeps the original error in the chain, so
the caller gains context without losing the ability to match on the cause.

## Approach

1. Loop over `p.subs` in order.
2. Call `sub.Do(job)`.
3. On the first non-nil error, return `fmt.Errorf("facadeerrwrap: %s: %w", sub.Name(), err)`.
4. Return `nil` once the loop finishes.
5. `Names` collects `sub.Name()` into a preallocated slice.

## Solution

```go
func (p *Pipeline) Run(job string) error {
	for _, sub := range p.subs {
		if err := sub.Do(job); err != nil {
			return fmt.Errorf("facadeerrwrap: %s: %w", sub.Name(), err)
		}
	}
	return nil
}

func (p *Pipeline) Names() []string {
	names := make([]string, 0, len(p.subs))
	for _, sub := range p.subs {
		names = append(names, sub.Name())
	}
	return names
}
```

## Walkthrough

With `inventory` succeeding and `payment` returning `errDeclined`, the loop runs
inventory (nil), runs payment, and wraps: the message becomes
`facadeerrwrap: payment: card declined`. `errors.Is(err, errDeclined)` unwraps one
level and matches, and `errors.As` finds a `*quotaError` the same way. `shipping`
is never reached, because `return` leaves the loop immediately.

The empty pipeline runs zero iterations and returns `nil` — no special case is
needed for it, and `Names()` returns an empty, non-nil slice.

## Pitfalls

- Formatting the cause with `%v` or `%s`: the message looks identical and
  `errors.Is` stops working — the failure only shows up in a caller far away.
- Collecting failures with `errors.Join` and returning them all, when the contract
  is the first failure and nothing after it.
- Wrapping with the pipeline's name only, which is the context the caller already
  had.
- Double-wrapping (`fmt.Errorf("%w", fmt.Errorf(...))`) so the message repeats
  the prefix twice.
- Building the message with string concatenation, producing a plain error with no
  `Unwrap` method at all.
- Returning the subsystem's error unchanged "because it is already descriptive" —
  descriptive to the subsystem, anonymous to the caller.
