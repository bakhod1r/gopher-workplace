# The Hot Loop That Boxes Every Observation

## Intuition

An `any` is two words: a type pointer and a data pointer. Putting an `int` into one therefore needs an address for the integer. The compiler will use the stack when it can prove the value does not escape, and it will use a shared static box for the values 0..255. Neither applies here: `fallback` is a function value, so the call is indirect and the argument must be assumed to escape, and production values are far above 255. The result is one heap allocation per observation.

`addInt` does the identical arithmetic without ever building an interface value, so the fix is to call it directly.

## Approach

1. Notice `Add` forwards through `a.fallback`, whose parameter is `any`.
2. Notice `fallback` does nothing but type-switch and call `a.addInt`.
3. Call `a.addInt` from `Add` directly, converting the `int` to `int64` as the type switch did.

## Solution

```go
a.addInt(int64(v))
```

## Walkthrough

`TestHotLoopIsAllocationFree` warms up and then measures 100 `Add` calls with values 1000..1099. With the bug, `AllocsPerRun` reports exactly 100 — one 8-byte box per call. `TestSmallValuesAreAllocationFree` runs the same loop with 0..99 and reports 0, because those box into the runtime's static small-integer array; that is why the bug survived review. After the fix both report 0, and `TestScaleStaysExact` still sees `Sum` = 14999850000 over 100000 observations, because `addInt` is the same code the type switch was reaching anyway.

## Pitfalls

- Changing `fallback` to take an `int64` instead of an `any`: the boxing is still there at the call site, and the fallback path exists precisely to accept unknown types.
- Caching a boxed value in a field and mutating it: an interface value is not a mutable box, and reassigning it allocates again.
- Concluding the loop is fine because the small-value test reports 0 allocations — the box cache only covers 0..255, so any realistic value pays.
