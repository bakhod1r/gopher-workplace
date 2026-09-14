# The Counter Panics On 32-bit Builds

## Intuition

On a 32-bit architecture, `int64` is 4-byte aligned in a struct even though atomic access to it requires 8-byte alignment. Go guarantees only that the *first word* of an allocated struct is 64-bit aligned. A `bool` at the front means the next field starts at offset 4 — legal for the compiler, fatal for `atomic.AddInt64`.

## Approach

1. Declare the 64-bit counters first, then the small fields.

## Solution

```go
hits    int64
misses  int64
enabled bool
```

The better long-term fix is to use the typed atomics, which document the intent and carry the alignment with them:

```go
hits    atomic.Int64
misses  atomic.Int64
enabled bool
```

## Walkthrough

On amd64 the compiler pads after the `bool` and `hits` lands at offset 8 — aligned, harmless, undetectable. On 386 or arm the same declaration puts it at offset 4 and the first `atomic.AddInt64` panics. A test that waits for the crash therefore never fires on the machine the code is written on.

So the test asserts the rule instead of the symptom: the 64-bit fields lead the struct. That is the only placement Go guarantees to be 64-bit aligned on every architecture, and it fails deterministically on any machine when the `bool` is put in front.

## Pitfalls

- "It works on my machine" for anything alignment-related; the failing platform is by definition the one you are not testing on.
- Fixing it by adding manual padding bytes, which works until someone reorders the fields again.
- Mixing `atomic.AddInt64(&s.n, …)` with a plain `s.n` read elsewhere — the alignment is fixed and the race is not.
