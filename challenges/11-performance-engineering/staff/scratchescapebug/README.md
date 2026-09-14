# The Scratch That Left The Stack

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The integer formatter on the logging hot path renders digits into a fixed-size
array declared inside the function, specifically so the compiler can keep it on
the stack. The encoder also remembers the last value it rendered, for the
diagnostics endpoint. The allocation profile shows two allocations per call
where the design called for one, and the second one is a 24-byte array.

## Task

Fix the single planted bug in [scratchescapebug.go](scratchescapebug.go):

1. Stop the scratch array from outliving the call.
2. `Last` must still return the most recently encoded value.
3. `Encode` must cost one allocation per call — the result string.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  e := NewEncoder(); e.Encode(1234567)
Output: "1234567"
```

**Example 2:**

```
Input:  e := NewEncoder(); e.Encode(9); e.Encode(1234567); e.Last()
Output: "1234567"
```

**Example 3:**

```
Input:  AllocsPerRun over Encode on a warm encoder
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Escape analysis** | A local is stack-allocated only if the compiler can prove nothing outliving the call points at it. |
| 2 | **Storing a slice stores a pointer** | Assigning a slice into a field makes its backing array escape, however local it looks. |
| 3 | **Copy into owned storage** | `append(dst[:0], src...)` reuses the field's own buffer and leaves the scratch behind. |

## Hint

Ask what the encoder still points at after `Encode` returns.

## Validate

```bash
make verify
```
