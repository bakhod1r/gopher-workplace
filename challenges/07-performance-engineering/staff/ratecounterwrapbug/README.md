# The Delta That Went Backwards

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

Packet rates are derived from a 32-bit counter register on the NIC by
subtracting successive readings. On a quiet link the numbers are perfect. On a
10G link the register rolls over every few hours, and every rollover puts a
single absurd spike into the rate series and leaves the running total short.

## Task

Fix the single planted bug in [ratecounterwrapbug.go](ratecounterwrapbug.go):

1. Make `Delta` return the true number of events between two readings.
2. It must be correct when the reading is smaller than the previous one because
   the 32-bit register wrapped.
3. `Total` must stay exact across many rollovers.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  c := NewCounter(100); c.Delta(150)
Output: 50
```

**Example 2:**

```
Input:  c := NewCounter(0xFFFFFFF0); c.Delta(0x0000000F)
Output: 31
```

**Example 3:**

```
Input:  c := NewCounter(0xFFFFFFFF); c.Delta(0)
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unsigned subtraction wraps by definition** | `uint32` arithmetic is modulo 2^32, which is exactly the register's behaviour. |
| 2 | **Widening loses the wrap** | Promoting both operands to `int64` first turns a modular difference into a negative number. |
| 3 | **`uint64` of a negative value is enormous** | The spike in the rate series is a signed value reinterpreted as unsigned. |

## Hint

The register already does modular arithmetic; the question is whether the
subtraction is allowed to do the same.

## Validate

```bash
make verify
```
