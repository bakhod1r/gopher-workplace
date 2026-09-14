# A Running Sum That Drifts

## Intuition

A window covering `[i-n+1, i]` is created by adding `samples[i]` and removing `samples[i-n]` — the element immediately *before* the new window, not its first member.

## Approach

1. Subtract the sample `n` positions back.

## Solution

```go
sum += samples[i] - samples[i-n]
```

## Walkthrough

With the bug, the first sliding step removes `samples[1]` — which is still inside the new window — and leaves `samples[0]` in the sum forever. The window means stay plausible and every one after the first is wrong.

## Pitfalls

- Off-by-one indexing in any incremental accumulator; the result is a slow drift, not a crash.
- Testing only the first window, which is computed directly and always correct.
- Skipping the direct-computation cross-check that would catch this in one test.
