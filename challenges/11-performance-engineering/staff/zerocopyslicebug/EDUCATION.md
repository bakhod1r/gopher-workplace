# The Decoded Record Changes When The Next One Arrives

## Intuition

A slice expression produces a new header pointing at the same array. Handing that out is only correct if the array's owner will not write to it again — and a decoder's whole reason for keeping one buffer is that it will.

## Approach

1. Copy the prefix into memory the caller owns.

## Solution

```go
return bytes.Clone(buf[:n])
```

`append([]byte(nil), buf[:n]...)` is identical without the import. Both return `nil` for an empty prefix, which satisfies the contract: `n <= 0` promises no bytes, not a non-nil slice.

## Walkthrough

The aliasing test is the direct one: with the bug, `&got[0] == &buf[0]`. The reuse test is the one that mirrors production — overwrite the buffer, watch the previously returned value change underneath the caller.

The allocation budget matters here as well as the correctness: cloning `buf[:n]` allocates `n` bytes, while cloning `buf` and then slicing would allocate the whole buffer. At a 4 KiB buffer and a 1 KiB record that is four times the garbage for the same answer.

## Pitfalls

- `copy(dst, src)` into a `dst` sized from the wrong length, silently truncating.
- Documenting "valid until the next Read" and expecting every caller to honour it; the ones that batch will not.
- Cloning defensively on a path where the buffer is *not* reused, paying for a copy nobody needs — the right answer depends on who owns the memory, and that belongs in the doc comment.
