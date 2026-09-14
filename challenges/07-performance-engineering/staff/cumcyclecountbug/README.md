# The Recursion That Doubled Its Own Cost

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The CPU profile viewer showed the recursive descent parser burning 340% of the process's wall time. Nobody could explain how one function spent more time than the profile collected in total. The self-time column was fine; only the cumulative column was impossible.

## Task

Fix the single planted bug in [cumcyclecountbug.go](cumcyclecountbug.go):

1. A function must contribute a sample's time once per sample, however many frames it occupies on that stack.
2. Flat, non-recursive stacks must keep working exactly as they do now.
3. No function's cumulative time may exceed the profile total.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Cumulative([{["leaf","mid","root"], 10}])
Output: map[leaf:10 mid:10 root:10]
```

**Example 2:**

```
Input:  Cumulative([{["walk","walk","walk","main"], 10}])
Output: map[walk:10 main:10]
```

**Example 3:**

```
Input:  CumulativeOf(20000 samples of 3ns, each 64 "parse" frames deep, "parse")
Output: 60000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cumulative versus self time** | Cumulative is "was this frame on the stack", a set question, not a count question. |
| 2 | **Recursion on a sampled stack** | One sample of a recursive chain is still one sample; repeated frames are the same activation. |
| 3 | **Invariants as tests** | "No part exceeds the whole" catches the class of bug even without a known-good expected map. |

## Hint

Look at what the inner loop does when the same name shows up twice in one stack.

## Validate

```bash
make verify
```
