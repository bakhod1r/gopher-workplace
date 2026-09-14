# The Diff That Celebrates Regressions

## Intuition

A delta is where you ended up minus where you started. Reversing the operands reverses every conclusion drawn from it.

## Approach

1. Subtract the base from the candidate.

## Solution

```go
delta := c - b
```

## Walkthrough

With the bug, a function dropping from 10 to 4 reports `+6` — the same row a regression would produce — so a dashboard that colours positive red flags the improvement and greenlights the regression.

## Pitfalls

- Reversing the operands in any change calculation; the row still looks plausible.
- Testing only with symmetric data, where the sign never matters.
- Leaving the convention undocumented, so the next reader inverts it again.
