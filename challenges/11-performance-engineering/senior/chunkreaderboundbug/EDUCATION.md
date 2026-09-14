# The Last Few Bytes Of Every Upload Are Missing

## Intuition

`i+size <= len(data)` stops as soon as a full chunk cannot be formed, so the remainder is never emitted. The condition is guarding the wrong thing: it is the slice's end index that must be clamped, not the loop that must stop early.

## Approach

1. Loop while any byte is left: `i < len(data)`.
2. Clamp the end with `min(i+size, len(data))`.

## Solution

```go
for i := 0; i < len(data); i += size {
	out = append(out, data[i:min(i+size, len(data))])
}
```

## Walkthrough

For `"abcde"` with size 2, the buggy loop runs at `i == 0` and `i == 2`, then stops because `4+2 > 5`, dropping `e`. The fixed loop runs a third time with the end clamped to 5. For `"abcd"` both versions emit the same two chunks and stop, because `i` lands exactly on `len(data)` and the condition is false — which is why exact multiples never showed the bug. Note the empty-input case needs no special handling: the loop body simply never runs.

## Pitfalls

- Clamping with `if end > len(data)` but forgetting the `size > len(data)` case, where the very first chunk is short.
- Emitting a final empty chunk on exact multiples, which downstream code often treats as end-of-stream.
- Returning views and then reusing `data`; the chunks alias it, so the caller must finish with them before overwriting.
