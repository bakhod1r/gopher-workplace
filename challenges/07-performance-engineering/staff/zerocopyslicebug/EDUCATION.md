# The Zero-Copy View That Overwrites Its Neighbour

## Intuition

`buf[i:end]` sets the length to `end-i` but leaves the capacity running all the way to `cap(buf)`. So the first chunk of a six-byte buffer has length 2 and capacity 6: `append` sees four spare bytes, decides no new array is needed, and writes the appended byte straight over the first byte of chunk 1. Nothing errors, nothing allocates, and the corruption is invisible until someone reads the next frame.

## Approach

1. Cap the capacity at the same place the length ends.
2. The three-index form `buf[i:end:end]` gives a slice of length `end-i` and capacity `end-i`.
3. With no spare capacity, an append is forced to allocate a fresh array and copy — the caller gets their trailer byte and the parent buffer is untouched, while a plain read or a write within the chunk still aliases the parent as before.

## Solution

```go
out = append(out, buf[i:end:end])
```

## Walkthrough

`Chunk([]byte("abcdef"), 2)` with the two-index form returns chunk 0 as `len 2, cap 6`. `append(chunks[0], 'Z')` writes 'Z' at index 2 of the parent, so the parent becomes `abZdef` and chunk 1 reads `Zd` instead of `cd`. `Spare(chunk 0)` reports 4 — four bytes belonging to other chunks that this chunk is allowed to write.

With `buf[i:end:end]`, chunk 0 is `len 2, cap 2`. The same append allocates a new three-byte array, copies `ab` into it, and appends 'Z' there; `chunks[1]` still reads `cd` and the parent is still `abcdef`. The scale test appends to each of 100000 chunks in turn and requires the next chunk and the whole parent to stay byte-identical, and `Split` shows the same failure through the second door: appending to the header overwrote the payload in place.

## Pitfalls

- `append([]byte(nil), buf[i:end]...)` — safe, but it copies every chunk, which is exactly the allocation the decoder removed.
- `buf[i:end:cap(buf)]` — spelled with three indices and identical to the bug.
- Documenting "callers must not append" instead of capping: the API hands out a slice, and appending to a slice is what callers do.
