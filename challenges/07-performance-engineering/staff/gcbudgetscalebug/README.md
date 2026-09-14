# The Heap Goal That Wrapped Around

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The admission controller computes the next heap goal from the live set and the configured growth percentage, the same arithmetic `GOGC` does. On the small services it matches the runtime exactly. On the cache tier, which runs a multi-gigabyte live heap, the controller reports a heap goal below the live set, decides there is no headroom left, and sheds every request it is offered.

## Task

Fix the single planted bug in [gcbudgetscalebug.go](gcbudgetscalebug.go):

1. `Target` must be `LiveBytes * (100 + GOGC) / 100` for every live set up to a terabyte.
2. The result must never be below the live set, and headroom must never be negative.
3. The small-heap results must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Budget{LiveBytes: 4 << 20, GOGC: 100}.Target()
Output: 8388608
```

**Example 2:**

```
Input:  Budget{LiveBytes: 8 << 30, GOGC: 100}.Target()
Output: 17179869184
```

**Example 3:**

```
Input:  Budget{LiveBytes: 1 << 20, GOGC: 50}.Target()
Output: 1572864
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Integer width in intermediates** | The result type does not widen the arithmetic; the operand types do. |
| 2 | **Conversion placement** | `int64(a32 * b32)` widens the wrapped product; `int64(a) * int64(b)` widens the operands. |
| 3 | **Scale-dependent arithmetic** | Byte counts cross 2^31 routinely — an overflow bug in a byte calculation is a production bug, not a theoretical one. |

## Hint

Look at which type the multiplication happens in, not the type it is returned as.

## Validate

```bash
make verify
```
