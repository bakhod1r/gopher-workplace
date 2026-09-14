# Error-Accumulating Builder

## Intuition

The chain has no place to put an error, so the builder keeps one. The first failure
latches, and every later setter returns immediately — the builder is now a dead
object that still satisfies the fluent interface. `Build` is the single point where
the latch becomes a real Go error.

This is the same shape as `bufio.Writer`'s sticky error or `sql.Rows.Err()`: do the
work optimistically, check once at the boundary.

## Approach

1. Every setter begins with `if m.err != nil { return m }`.
2. Validate, and on failure assign `m.err` and return without writing the field.
3. `Build` returns `m.err` first, then checks the recipient list.
4. Return `Message{}` alongside any error so no half-built product escapes.

## Solution

```go
func NewMail() *Mail { return &Mail{} }

func (m *Mail) To(addr string) *Mail {
	if m.err != nil {
		return m
	}
	if !validAddress(addr) {
		m.err = ErrBadAddress
		return m
	}
	m.msg.To = append(m.msg.To, addr)
	return m
}

func (m *Mail) Subject(s string) *Mail {
	if m.err != nil {
		return m
	}
	if s == "" {
		m.err = ErrEmptySubject
		return m
	}
	m.msg.Subject = s
	return m
}

func (m *Mail) Body(s string) *Mail {
	if m.err != nil {
		return m
	}
	m.msg.Body = s
	return m
}

func (m *Mail) Build() (Message, error) {
	if m.err != nil {
		return Message{}, m.err
	}
	if len(m.msg.To) == 0 {
		return Message{}, ErrNoRecipient
	}
	return m.msg, nil
}
```

## Walkthrough

`NewMail().Subject("").To("also-bad").Build()`: `Subject` latches
`ErrEmptySubject`; `To` sees a non-nil `err` and returns untouched, so the bad
address is never even parsed. `Build` reports the latched error. Swap the calls
and `ErrBadAddress` wins instead — the reported error is always the first thing
that actually went wrong in call order.

`ErrNoRecipient` is different in kind: nothing failed, something is missing. It can
only be judged once the chain is complete, so it belongs in `Build`, not in a setter.

## Pitfalls

- Overwriting `m.err` on each failure, which reports the *last* error instead of
  the first.
- Forgetting the guard in one setter, so a later call still mutates a failed builder.
- Returning `(m.msg, err)`, handing back a partially populated message.
- Validating recipients in `Build` by re-parsing — the error is already known;
  re-deriving it duplicates the rule.
- Panicking or returning `nil` from a setter, which breaks the chain the pattern exists to keep.
- Treating an empty body as an error; only the subject and the recipient list are constrained.
