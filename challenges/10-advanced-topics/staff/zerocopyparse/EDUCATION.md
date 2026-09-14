# Parsed Fields Change When The Next Record Is Read

## Intuition

`own := line` copies a slice header, not the bytes. Both fields are then views into the caller's read buffer, and the next record written into that buffer rewrites every field ever returned from it.

## Approach

1. Copy the line once, then slice the copy.

## Solution

```go
own := bytes.Clone(line)
```

## Walkthrough

One `bytes.Clone` allocates exactly `len(line)` bytes. `Key` and `Value` are both slices of that copy, so they own their storage jointly and cost nothing more — the dial asserts `AllocsPerRun <= 1`, which rules out the tempting alternative of cloning each part separately.

The three-index `own[:i:i]` on the key predates the fix and matters more after it: the key and value are adjacent in one array, so without the capacity cap an `append` to the key would write over the first byte of the value. That is what the overrun test checks.

The trade-off is explicit. The zero-copy version allocates nothing and is correct for a caller that consumes each field before reading the next record. The contract here promises more — fields the caller may collect — and a promise like that has to be paid for with a copy at the boundary.

## Pitfalls

- Cloning the key and value separately: correct, and twice the allocations.
- Cloning the whole read buffer instead of the line, which copies bytes that belong to nothing.
- Dropping the capacity cap after the fix, reintroducing a quieter aliasing bug between the two parts.
