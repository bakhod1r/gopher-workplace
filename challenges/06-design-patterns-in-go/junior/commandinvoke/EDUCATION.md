# Lights Under Command

## Intuition

A direct method call is a request that exists only for the instant it runs. The
command pattern freezes that request into a value: the receiver it acts on, the
arguments it needs, and a single `Execute()` that performs it. Once a request is a
value it can be put in a slice, sent down a channel, logged, scheduled, or replayed
— none of which a plain call supports.

The `Invoker` is the payoff. It runs requests without knowing what any of them do.

## Approach

1. Each command type stores `*Light` so its `Execute` mutates the caller's light.
2. `SetLevel` derives `On` from the level rather than taking a second flag.
3. `Run` walks the variadic slice in order, skips nil, calls `Execute`, counts.
4. `Executed` returns the accumulated field.

## Solution

```go
func (c TurnOn) Execute() { c.L.On = true }

func (c TurnOff) Execute() {
	c.L.On = false
	c.L.Level = 0
}

func (c SetLevel) Execute() {
	c.L.Level = c.Level
	c.L.On = c.Level > 0
}

func (i *Invoker) Run(cmds ...Command) int {
	n := 0
	for _, c := range cmds {
		if c == nil {
			continue
		}
		c.Execute()
		n++
	}
	i.count += n
	return n
}

func (i *Invoker) Executed() int { return i.count }
```

## Walkthrough

`inv.Run(SetLevel{&l, 40}, TurnOff{&l}, TurnOn{&l})` runs three closures over the
same pointer. `SetLevel` writes `{true, 40}`, `TurnOff` writes `{false, 0}`, and
`TurnOn` writes `{true, 0}` — the light ends on at level 0, which is exactly what
replaying those three requests in that order should produce. `Run` returns 3 and
adds 3 to the invoker's total.

Note that `Execute` has a **value** receiver, yet the light still changes: the copy
of `TurnOn` carries a copy of the *pointer*, and both copies point at the same
`Light`. That is why the same command value can be stored once and run repeatedly.

## Pitfalls

- Giving the commands a `Light` field instead of `*Light`: `Execute` then mutates a
  copy and the caller's light never changes.
- Calling `Execute` on a nil `Command` — the interface value is non-nil as a slice
  element only if you put something in it; `nil` here panics, so it must be skipped.
- Counting the nil entries anyway, so `Run` over-reports.
- Setting `On = true` unconditionally in `SetLevel`, which makes level 0 leave the
  light on.
- Overwriting `i.count` with the per-call count rather than adding to it.
- Teaching `Invoker` about `Light` (a type switch, a `*Light` field): the whole
  point is that the invoker is decoupled from the receiver.
- Forgetting the pointer receiver on `Run`, so the accumulated count is written to a
  copy and `Executed` stays 0.
