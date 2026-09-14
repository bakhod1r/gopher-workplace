# The Baseline That Moved Under The Comparison

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The regression bot loads one golden baseline profile at startup and diffs every candidate build against it. The first candidate of the day always gets a sensible report; every candidate after that shows enormous fake regressions in functions nobody touched. Restarting the bot "fixes" it until the next build lands.

## Task

Fix the single planted bug in [diffbaselinealiasbug.go](diffbaselinealiasbug.go):

1. `Diff` must return a new profile and leave the baseline it was given untouched.
2. Diffing the same pair twice must produce identical results.
3. The behaviour must hold at 50000 functions across repeated rounds.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Diff({"a":10}, {"a":15})
Output: {"a":5}, baseline still {"a":10}
```

**Example 2:**

```
Input:  baseline={"parse":100}; Diff(baseline, {"parse":130}) twice
Output: {"parse":30} both times
```

**Example 3:**

```
Input:  baseline={"parse":100,"encode":100}; Regressions against two candidates, threshold 50
Output: ["parse"] then ["encode"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps are reference types** | Assigning a map to a new variable copies the header, not the buckets. |
| 2 | **Input ownership** | A function that takes a caller's collection must say — and honour — whether it writes to it. |
| 3 | **Idempotence as a test** | Running the same pure computation twice and comparing catches every hidden write to an input. |

## Hint

Look at where the result profile comes from before anything is written into it.

## Validate

```bash
make verify
```
