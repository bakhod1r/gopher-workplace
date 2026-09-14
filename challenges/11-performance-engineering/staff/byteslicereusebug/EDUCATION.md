# Every Record In The Batch Is The Last One

## Intuition

`scratch` is one array. Appending it to `out` stores a header pointing into that array; the next iteration resets the length to zero and overwrites the bytes. All the stored headers describe the same memory, so the batch ends up holding the last record `n` times.

## Approach

1. Append a copy of the rendered bytes, keeping the scratch buffer for the rendering itself.

## Solution

```go
out = append(out, append([]byte(nil), scratch...))
```

`bytes.Clone(scratch)` says the same thing more plainly.

## Walkthrough

The shared-memory test is the mechanical proof: with the bug, `&got[0][0] == &got[1][0]`. The content test shows what that means in practice — three records that all read `id-3`.

The allocation budget is deliberately not zero. One copy per record is unavoidable once the records outlive the loop; what the scratch buffer still saves is the repeated growth of a fresh buffer per record, since `append` into the reused array never has to reallocate after the first few ids. Trading `n` growths for `n` exactly-sized copies is the whole point.

## Pitfalls

- Allocating a fresh scratch per iteration to "fix" it, which throws away the reuse the code was written for.
- Cloning with `scratch[:len(scratch):len(scratch)]` — a full slice expression bounds the capacity but still shares the array.
- Retaining a subslice of a much larger buffer, which keeps the whole buffer alive; clone the part you keep.
