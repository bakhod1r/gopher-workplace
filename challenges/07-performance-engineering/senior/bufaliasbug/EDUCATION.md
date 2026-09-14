# Yesterday's Record Rewrites Itself

## Intuition

`f.scratch` is one array reused forever. Returning it hands every caller a window onto the same memory, and the next `Format` truncates and rewrites it under their feet. The values are not lost at the moment of the call — they are lost at the moment of the *next* call, which is why immediate printing looks fine.

## Approach

1. Return a copy, keeping the scratch buffer for reuse.

## Solution

```go
return bytes.Clone(f.scratch)
```

`append([]byte(nil), f.scratch...)` is the same thing without the import.

## Walkthrough

`first := f.Format("a","1")` returns a slice of length 3 over the scratch array. `f.Format("b","2")` resets the length to 0 and writes `b=2` into the same three bytes, so `first` now reads `b=2`. The result-identity test makes it explicit: with the bug, `&a[0] == &b[0]`.

The remaining cost is one allocation per record, not one buffer per record: the scratch array's capacity is still reused for the formatting work itself, which is where the growth-by-append cost lived.

## Pitfalls

- Documenting "the returned slice is only valid until the next call" and expecting callers to honour it — some will store it.
- `copy(dst, src)` into a `dst` that is too short, which silently truncates; `bytes.Clone` sizes itself.
- The same aliasing through `unsafe.String` or `string(b)` in reverse — converting back and forth to dodge the copy reintroduces the shared memory.
