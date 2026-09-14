# Reset Forgets a Field

## Intuition

`Reset` clears three of the builder's four fields. `limit` survives, so it behaves
like a sticky global for the rest of that builder's life. Nothing about the code
looks wrong locally — the omission is only visible against the struct definition.

Field-by-field resets rot exactly this way: someone adds `limit` (or `format`, or
`timezone`) to the builder and to the setters, and forgets the third place.

## Approach

1. Reset the whole struct rather than enumerating fields.
2. `*b = Builder{}` is a single assignment that cannot drift from the type.
3. Keep returning `b` so `Reset` stays chainable.

## Solution

```go
func (b *Builder) Reset() *Builder {
	*b = Builder{}
	return b
}
```

## Walkthrough

`b := NewBuilder().Limit(500); b.Build(); b.Reset().Title("t").Build()`: with the
bug, `Reset` clears the title and both slices, leaves `limit` at 500, and the second
report inherits it. With `*b = Builder{}`, every field including `limit` returns to
its zero value, so the second report matches one from a fresh builder.

Note `Build` was already correct: it copies `columns` and `filters` into the product
with `append([]string(nil), …)`, so the returned `Report` does not alias the builder
and later `Column` calls cannot mutate an already-returned report.

## Pitfalls

- Adding `b.limit = 0` and calling it done — correct today, and the same trap for
  the next field someone adds.
- `b = &Builder{}` instead of `*b = Builder{}`: that rebinds the local parameter and
  leaves the caller's builder untouched.
- `b.columns = b.columns[:0]` as a "cheap" reset: it keeps the backing array alive,
  which is fine for the builder but dangerous the moment `Build` stops copying.
- Making `Reset` return a *new* builder — the reuse call sites keep their old
  pointer, so nothing changes for them.
