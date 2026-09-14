# The Heap Report Says Four Gigabytes No Matter How Big The Heap Gets

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The capacity dashboard reads its numbers from heap captures. On small services it agrees with the runtime to the byte. On the large ones it reports totals that are not merely wrong but arbitrary — a heap that grew from 7 GiB to 9 GiB was reported as shrinking. The object count next to it is correct the whole time.

## Task

Fix the single planted bug in [histoverflowbug.go](histoverflowbug.go):

1. Find and fix the one bug so `TotalBytes` is exact for any histogram the wire format can express.
2. The stored `sizes` and `counts` stay `uint32` — that is the capture format and it is not the problem.
3. Summing must stay a single pass with no per-bucket allocation.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New([16 64], [2 1])
Output: TotalBytes() == 96
```

**Example 2:**

```
Input:  New([4096], [2000000])
Output: TotalBytes() == 8192000000
```

**Example 3:**

```
Input:  1000 buckets of 8 objects x 1 MiB
Output: TotalBytes() == 8388608000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Unsigned arithmetic wraps** | Go defines `uint32` overflow as wrapping; there is no panic and no vet warning to tell you it happened. |
| 2 | **Operand width decides result width** | `uint32 * uint32` is computed in 32 bits. Converting afterwards preserves the wrapped value. |
| 3 | **Accumulators outgrow their elements** | Each input can be in range while the running sum is not; size the accumulator for the sum. |

## Hint

Every input value fits in 32 bits. Does everything the function computes?

## Validate

```bash
make verify
```
