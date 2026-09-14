# The Reader That Hands Out Its Own Buffer

## Intuition

`r.buf = append(r.buf[:0], ...)` is the right way to decode without allocating — it reuses one backing array. Returning that slice makes the reuse visible to callers: the next `Next` overwrites the bytes the previous caller is still holding. Reuse and sharing cannot both be true.

## Approach

1. Keep the decode through `r.buf` exactly as it is; that is where the allocation savings live.
2. Copy the decoded bytes into a fresh slice at the return.
3. Use `append([]byte(nil), r.buf...)` so no new import is needed.

## Solution

```go
return append([]byte(nil), r.buf...), true
```

## Walkthrough

On the payload `"alpha\nbeta\ngamma"`, `Next` returns `r.buf` three times. Each call does `r.buf = append(r.buf[:0], record...)`, which writes over the same array: after the third call the array holds `gamma`, and the three slices the caller collected have lengths 5, 4 and 5 over that one array. `ReadAll` therefore reports `["gamma" "gamm" "gamma"]` — the observed failure, where record 1 is a four-byte prefix of the last record because that record was shorter.

At scale the effect collapses the whole batch: `Distinct` over 100000 unique numeric records returns 5, one entry per distinct record length rather than per distinct record.

With the copy, each returned slice owns its own array, so the reader is free to keep bumping through `r.buf`. `Distinct` returns 100000 and `ReadAll` reproduces the payload in order. The reader still allocates only once per record handed out, not once per byte scanned.

## Pitfalls

- `return r.buf[:len(r.buf):len(r.buf)]`: a full slice expression stops appends from writing past the end, but the reader overwrites from index 0, so the caller's bytes still change.
- Allocating a fresh `r.buf` each call instead of copying at the return: correct, and it throws away the reuse the type exists for.
- Returning `[]byte(string(r.buf))`: it copies, but through an intermediate string, so every record costs two allocations instead of one.
