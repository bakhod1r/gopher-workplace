# A Median That Leans High

## Intuition

With an even number of samples there is no single middle. Integer division picks the upper one, and the definition asks for the average of both.

## Approach

1. Average `s[mid-1]` and `s[mid]`.

## Solution

```go
return (s[mid-1] + s[mid]) / 2
```

## Walkthrough

For `[-10 -1 1 10]` the correct median is 0. The bug returns 1 — the upper middle — so a perfectly symmetric distribution reports a positive centre, and every even-sized summary is biased in the same direction.

## Pitfalls

- Assuming the odd-count path is the whole implementation because it is the one you tested.
- Returning a real sample for an even count "because a median should be a real observation"; that is nearest-rank, a different definition to state explicitly.
- Building a spread estimate like MAD on top of a biased median, which propagates the error twice.
