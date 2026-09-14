# The Missing 90%

## Intuition

The comma-ok form asks "was this key present". The answer is interesting, but the action taken on it — skip the sample — quietly deletes most of the profile.

## Approach

1. Take the label value directly; a missing key and a nil map both give `""`.

## Solution

```go
v := s.Labels[key]
```

## Walkthrough

Ten labelled units and ninety unlabelled ones produce a total of 10 with the bug and 100 without it. Every percentage computed from those groups is then a share of a denominator that silently excludes 90% of the work.

## Pitfalls

- Using the comma-ok form to filter when it was only meant to inform.
- Reporting label shares without checking they sum to the profile total.
- Assuming every sample carries the labels you care about; `pprof.Do` only tags the code that runs inside it.
