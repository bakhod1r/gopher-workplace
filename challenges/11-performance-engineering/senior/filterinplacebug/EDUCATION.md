# Filtering Into The Wrong Slice

## Intuition

The in-place filter idiom is `out := s[:0]` — same array, zero length, so the first `append` writes over `s[0]`, which the range loop has already read. Start from `s` instead and the length is already `len(s)`, so every `append` writes *past* the input, hits the capacity limit, and allocates a fresh, larger array holding the original samples followed by the survivors.

## Approach

1. Start the result at zero length over the same array: `samples[:0]`.

## Solution

```go
kept := samples[:0]
```

## Walkthrough

For `[1 9 2 8]` with a minimum of 5, the bug returns `[1 9 2 8 9 8]` — six samples from an allocation the function was written to avoid. The `cap` assertion is what names the real defect: the result no longer shares the caller’s array.

## Pitfalls

- Reading the input again after calling an in-place filter — it has been overwritten.
- Using `s[:0]` while another goroutine still holds the same slice.
- Checking only `len` in tests, which cannot tell a reused array from a fresh one.
