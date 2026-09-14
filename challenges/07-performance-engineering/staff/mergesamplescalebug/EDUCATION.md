# The Profile Merge That Loses Samples

## Intuition

The first loop copies `a` into the output. The second loop is supposed to fold `b` into the same map, but it assigns rather than accumulates. For a stack only `b` knows about, assignment and accumulation agree — the missing key reads as zero. For a stack both profiles contain, assignment throws `a`'s contribution away.

That is why the symptom is so misleading: rare stacks merge correctly, and the hot stacks that appear in every instance's profile are exactly the ones that lose the most.

## Approach

1. Recognise that the output already holds `a`'s count for the shared stacks.
2. Accumulate `b`'s count on top of it with `+=`.

## Solution

```go
out.Samples[stack] += n
```

## Walkthrough

`TestMergeAtScalePreservesEverySample` builds two profiles over the same 1000 stacks with 100000 additions each. `a.Total()` is 400000 and `b.Total()` is 300000. With the bug, `Merge` writes `a`'s 1000 entries and then overwrites all 1000 of them with `b`'s, so the merged total is 300000 — every one of `a`'s samples is gone, and the failure message reports the 400000 dropped. With `+=`, the total is 700000, matching `a.Total()+b.Total()` exactly. `TestMergeDisjointProfiles` passes either way, which is precisely how the bug survived.

## Pitfalls

- `out.Samples[stack] = a.Samples[stack] + n` : correct here by accident, but it reaches back into `a` rather than into the accumulator, so it breaks the moment `Merge` is used as a fold step over more than two profiles.
- Returning `b` with `a` folded in: it mutates the caller's profile, which `TestMergeDoesNotMutateInputs` catches.
- "Fixing" the total by summing separately while leaving the per-stack map wrong: `Hottest` still reports the wrong stack counts, and the two numbers then disagree.
