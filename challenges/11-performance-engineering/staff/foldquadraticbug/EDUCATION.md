# Rendering The Report Costs More Than Collecting It

## Intuition

`out += r + "\n"` allocates a fresh string big enough for both sides and copies everything into it. The result is thrown away on the next iteration. Over `n` rows that is `n` allocations and `n²/2` bytes copied — the report is rewritten from the beginning once per line.

## Approach

1. Write into a `strings.Builder`.
2. Reserve the total size first when it is cheap to compute.

## Solution

```go
var sb strings.Builder
n := 0
for _, r := range rows {
	n += len(r) + 1
}
sb.Grow(n)
for _, r := range rows {
	sb.WriteString(strings.TrimSpace(r))
	sb.WriteByte('\n')
}
return sb.String()
```

Without the `Grow` the builder still doubles rather than reallocating per row, which is linear overall and passes the scale test; the reservation is what brings the allocation count down to one.

## Walkthrough

At 200,000 rows averaging fifteen bytes, the buggy version copies roughly 300 GB. The builder copies three megabytes once, plus whatever growth steps are left after the reservation. Both versions produce byte-identical output, which is why this survives every correctness test ever written for it and only shows up as a line in a CPU profile.

## Pitfalls

- `bytes.Buffer` then `String()`, which copies the whole buffer one final time; `strings.Builder` exists to avoid exactly that.
- `strings.Join(rows, "\n")` plus a trailing newline — correct and linear, but it builds an intermediate when the rows must be transformed first.
- Reserving with a wrong estimate: too small reintroduces growth, far too large wastes the memory the report was trying to bound.
