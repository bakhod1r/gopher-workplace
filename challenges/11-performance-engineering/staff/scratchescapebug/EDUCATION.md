# The Append API Allocates Even When Given A Buffer

## Intuition

The whole point of taking `dst` is that the memory decision belongs to the caller. Allocating a local buffer and returning it takes that decision back: the buffer escapes — it outlives the call — so it must be heap-allocated, every time, no matter what the caller supplied.

## Approach

1. Start from `dst`.

## Solution

```go
out := dst
```

The rest of the function already appends, so it grows `dst` only if the caller's capacity runs out — which is exactly the contract of `strconv.AppendInt`, `append` itself, and every `AppendX` in the standard library.

## Walkthrough

`AllocsPerRun` with a 64-byte buffer is zero once `dst` is used: `append` finds room, `strconv.AppendInt` finds room, and nothing escapes. With the bug it is one per call, and the capacity test shows why — the returned slice has the local buffer's capacity, not the caller's.

The preservation test guards the other half of the contract. Callers of an `Append`-style function expect to build up a line across several calls; a version that quietly starts from empty corrupts that even when the allocation cost happens not to matter.

## Pitfalls

- `dst = dst[:0]` at the top, which respects the memory and destroys the contents.
- Returning `dst` while also keeping a reference to it in a struct field; the caller's next write then mutates your state.
- Assuming zero allocations regardless of input — a caller passing `nil` still gets one, and that is correct.
