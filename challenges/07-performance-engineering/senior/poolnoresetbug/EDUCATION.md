# The Pool That Remembers Too Much

## Intuition

A pool is a memory recycler. The bytes it returns are the bytes you put in, so the length field still describes the previous payload. Appending to it appends *after* that payload.

## Approach

1. Reslice the recycled buffer to zero length before handing it out, keeping the backing array.

## Solution

```go
return b[:0]
```

## Walkthrough

`Render(p, "a", "1")` builds `"a=1"` in a fresh 64-byte buffer and puts it back with length 3. The next `Get` returns that same 3-byte-long slice, so the next render appends onto it and produces `"a=1b=2"`. `b[:0]` sets the length to 0 while `cap(b)` stays at 64, so the next append writes over the old bytes instead of after them.

## Pitfalls

- `b = nil` or `b = make([]byte, 0, 64)` "resets" the buffer by discarding the capacity, which turns the pool into an allocator with extra steps.
- Resetting in `Put` *and* `Get`; harmless but it means neither place is the documented contract.
- Trusting the caller to reset: any single caller that forgets reintroduces the bug for everyone.
