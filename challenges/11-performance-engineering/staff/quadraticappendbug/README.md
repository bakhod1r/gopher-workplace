# Reversing The Sample List Takes Longer Than Collecting It

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Rendering a profile capture of a few hundred thousand samples takes minutes, and profiling the profiler shows almost all of it inside the function that puts the newest sample first. On a thousand samples it is instant; at three hundred thousand it is quadratic and the machine is copying gigabytes.

## Task

Fix the single planted bug in [quadraticappendbug.go](quadraticappendbug.go):

1. Find and fix the one bug so the work is linear in the number of samples.
2. The preallocated output slice must actually be used: the whole call allocates at most once.
3. The result order and duplicate handling must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Recent(["a" "b" "c"])
Output: ["c" "b" "a"]
```

**Example 2:**

```
Input:  Recent(["a" "a" "b"])
Output: ["b" "a" "a"]
```

**Example 3:**

```
Input:  Recent(300000 samples)
Output: reversed, in well under a second
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Prepending is not appending** | `append([]T{x}, s...)` allocates a new array and copies everything, every iteration. |
| 2 | **Σ i = n²/2** | Copying a growing prefix `n` times is quadratic; the profile shows it as time in `memmove`. |
| 3 | **Reverse after collecting** | Append in order, then reverse once — two linear passes beat one quadratic one. |

## Hint

Count how many strings are copied on the last iteration, then sum over all of them.

## Validate

```bash
make verify
```
