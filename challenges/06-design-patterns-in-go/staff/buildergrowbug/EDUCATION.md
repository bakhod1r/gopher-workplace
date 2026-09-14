# Quadratic Render

## Intuition

Go strings are immutable, so `out += l + "\n"` cannot extend anything: it allocates
a new string the size of everything so far plus the new line, copies the old
contents in, and drops the previous one. Over N lines that is N allocations and
roughly N²/2 bytes copied — the shape the profile showed.

A `strings.Builder` writes into one growable `[]byte` and converts it to a string
at the end without copying. `Grow` with the exact size the builder already tracked
removes even the growth reallocations, leaving a single buffer allocation.

## Approach

1. Declare a `strings.Builder`.
2. `Grow(d.size)` — the size was accumulated in `Line`, so it is exact.
3. Write each line and its `'\n'`.
4. Return `sb.String()`.

## Solution

```go
func (d *Doc) Render() string {
	var sb strings.Builder
	sb.Grow(d.size)
	for _, l := range d.lines {
		sb.WriteString(l)
		sb.WriteByte('\n')
	}
	return sb.String()
}
```

Without an import, the same shape works with a byte slice:

```go
buf := make([]byte, 0, d.size)
for _, l := range d.lines {
	buf = append(buf, l...)
	buf = append(buf, '\n')
}
return string(buf)
```

That costs one extra copy in `string(buf)`, which still fits the ceiling.

## Walkthrough

At 8192 lines the buggy loop reports exactly 8192 allocations per `Render`, and the
count tracks the line count one-for-one — that proportionality is the diagnosis. With
`Grow(d.size)` the counter drops to 1: one buffer, sized once, never reallocated.
`strings.Builder.String()` does not copy, because the builder guarantees nobody else
holds the buffer.

`Render` stays repeatable: it reads `d.lines` and builds a new string each time,
never consuming the accumulated state.

## Pitfalls

- `strings.Join(d.lines, "\n") + "\n"` — linear, but two allocations plus a full
  extra copy, and it renders an empty document as `"\n"` instead of `""`.
- Using `strings.Builder` without `Grow`: correct and linear, but the buffer doubles
  its way up, costing ~14 allocations at 8192 lines and failing the ceiling.
- `bytes.Buffer` plus `buf.String()`, which copies the whole buffer on every call.
- Caching the rendered string in the `Doc` — it makes the benchmark look perfect and
  goes stale the moment another `Line` is added.
- Copying a `strings.Builder` after first use; it panics, on purpose.
