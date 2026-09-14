# One Button, Many Commands

## Intuition

Once a request is an object, a *group* of requests can be an object too — and if the
group implements the same interface as its members, nothing that runs commands has
to know the difference. `Execute` on a macro is `Execute` on each member; `Execute`
on a member that happens to be another macro recurses without a single line of code
saying so.

The nil filtering is not decoration. A `[]Command` can legally hold a nil interface
value, and calling `Execute` on it panics at run time. Rejecting nils where they
enter (`NewMacro`, `Add`) means `Execute` stays a three-line loop with no guard.

## Approach

1. `NewMacro` allocates a `*Macro` and appends each non-nil argument.
2. `Add` does the same append and returns `m` for chaining.
3. `Len` returns `len(m.cmds)` — a nested macro is one element.
4. `Execute` ranges over `m.cmds` and calls `Execute` on each.

## Solution

```go
func NewMacro(cmds ...Command) *Macro {
	m := &Macro{}
	return m.Add(cmds...)
}

func (m *Macro) Len() int { return len(m.cmds) }

func (m *Macro) Add(cmds ...Command) *Macro {
	for _, c := range cmds {
		if c != nil {
			m.cmds = append(m.cmds, c)
		}
	}
	return m
}

func (m *Macro) Execute() {
	for _, c := range m.cmds {
		c.Execute()
	}
}
```

## Walkthrough

`inner := NewMacro(b, c)` holds two commands. `outer := NewMacro(a, inner, d)` holds
three: `a`, the macro, and `d` — hence `outer.Len() == 3`. `outer.Execute()` calls
`a.Execute()`, then `inner.Execute()`, which loops over its own two and calls
`b.Execute()` and `c.Execute()`, then `d.Execute()`. The log reads `a b c d`, and
the outer loop never learned that element 1 was special.

Nothing is consumed by running: `Execute` only reads `m.cmds`, so a second call
replays the identical sequence. That is what makes a macro schedulable.

## Pitfalls

- Returning `Macro` instead of `*Macro` from `NewMacro`: the methods are on the
  pointer, so the value would not satisfy `Command` and `Add` could not mutate.
- Clearing `m.cmds` inside `Execute` ("consuming" the macro), which breaks replay.
- Skipping the nil filter and panicking on the first nil entry at run time.
- Filtering nils inside `Execute` instead of at the boundary — the count from `Len`
  then disagrees with what actually runs.
- Flattening nested macros into the parent at construction: `Len` would report 4 for
  the example above, and the inner macro could no longer be changed independently.
- Having `Add` return a new macro rather than the receiver, so chained calls silently
  drop earlier commands.
- Appending to a shared package-level slice instead of the macro's own field, which
  makes every macro contain every command ever added.
