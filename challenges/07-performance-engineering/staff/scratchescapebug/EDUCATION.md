# The Scratch That Left The Stack

## Intuition

`var scratch [24]byte` can live on the stack only if nothing that survives the
call refers to it. `e.last = b` stores a slice header pointing into `scratch`
into a heap object that outlives the call, so escape analysis has no choice: it
moves `scratch` to the heap and every call allocates it. The array being fixed
size and function-local does not matter — what matters is where a pointer to it
ends up.

## Approach

1. Keep the digits, drop the pointer.
2. Copy the bytes into the buffer `e.last` already owns, reusing its capacity.

## Solution

```go
e.last = append(e.last[:0], b...)
```

## Walkthrough

`NewEncoder` gives `e.last` 24 bytes of capacity. `append(e.last[:0], b...)`
resets the length to zero and copies the seven digits of 1234567 into that
existing array, so it never grows and never allocates. Nothing now points into
`scratch`, so it stays on the stack. `AllocsPerRun` over a warm encoder reports
2 with the bug — the escaped scratch plus the result string — and 1 with the
fix. The behaviour of `Last` is identical either way, which is why only the
allocation ceiling catches this.

## Pitfalls

- `e.last = b[:len(b):len(b)]` — a full slice expression bounds future appends
  but still stores a pointer into `scratch`, so it still escapes.
- `e.last = make([]byte, len(b)); copy(e.last, b)` — the scratch stays on the
  stack, but now every call allocates a fresh buffer, so the ceiling still
  fails.
- Storing `string(b)` in a `string` field — that copies, but it changes the
  struct's type and pays a second string allocation per call on top of the
  result.
