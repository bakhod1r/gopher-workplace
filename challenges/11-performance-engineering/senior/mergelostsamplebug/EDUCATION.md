# Merging Ten Profiles Loses Nine

## Intuition

Merging is accumulation. Assignment to a map key does the opposite: it throws away whatever was there, so only the last profile to mention a symbol survives.

## Approach

1. Add into the existing total instead of overwriting it.

## Solution

```go
totals[e.Name] += e.Value
```

## Walkthrough

`Merge([[{a 1}], [{a 2}]])` visits `a` twice. With `=`, the map holds 1 and then 2, and the report says 2. With `+=`, the missing entry reads as the zero value, so the first write behaves like an assignment and the second adds: 3. The same fix also makes repeats within one profile sum, which is why example 2 is a separate case.

## Pitfalls

- Reaching for an `if _, ok := m[k]; !ok` guard — the zero value already makes `+=` correct on first sight.
- Merging profiles of different durations without normalising; the sum is right but the comparison between symbols across runs may not be what you want.
- Skipping the invariant check: merged total should equal the sum of input totals, and asserting it catches this class of bug immediately.
