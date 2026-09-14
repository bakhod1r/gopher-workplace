# The Builder Reallocates Its Way Through Every Deep Stack

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Folding a capture's stacks is allocating far more than the output size explains. The size of each line is computed up front — the loop that measures it is right there — and then thrown away: the builder starts from nothing and doubles its way to the answer, copying everything it has written so far each time. A 64-frame stack costs several allocations instead of one.

## Task

Fix the single planted bug in [stringbuildergrowbug.go](stringbuildergrowbug.go):

1. Find and fix the one bug so the computed size is used to reserve the buffer.
2. The whole call must perform at most one allocation for a 64-frame stack.
3. The rendered output must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Join(["a" "b" "c"])
Output: "a;b;c"
```

**Example 2:**

```
Input:  Join(["main"])
Output: "main"
```

**Example 3:**

```
Input:  Join(64 frames)
Output: AllocsPerRun <= 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`strings.Builder.Grow`** | Reserves capacity once; without it the builder doubles, copying on each growth. |
| 2 | **Amortised is not free** | Doubling is O(n) overall but still several allocations and copies per call. |
| 3 | **Measure then reserve** | When the exact output size is computable, computing it and not using it is the waste. |

## Hint

`n` is computed and then never mentioned again.

## Validate

```bash
make verify
```
