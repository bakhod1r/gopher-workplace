# Reading Past The End Of The Data

## Intuition

`data[i:end]` is legal for any `end` up to `cap(data)`, not `len(data)`. Clamping against the capacity therefore removes the panic *and* the correctness: the final chunk quietly extends into bytes the caller never filled.

## Approach

1. Clamp the chunk end against the length of the data.

## Solution

```go
end := min(i+size, len(data))
```

## Walkthrough

With a 10-byte read buffer holding a 5-byte read, `data` has `len` 5 and `cap` 10. The last chunk starts at index 4 and clamps to `cap` 10, so it comes back 6 bytes long — one real byte plus five bytes of whatever the previous read left there. Clamping to `len` gives the single byte `"e"`, and `CountBytes` lines up with `len(data)` again.

## Pitfalls

- Clamping against `cap` on purpose "to avoid a panic": `len` never panics either, and it is the correct bound.
- Using a full slice expression `data[i:end:end]` as the fix — worth doing to stop downstream appends, but it does not correct the bound.
- Testing only with `data` whose `len` equals its `cap`, where the two clamps agree.
