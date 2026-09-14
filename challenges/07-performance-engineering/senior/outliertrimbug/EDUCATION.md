# A Trim That Only Cuts One End

## Intuition

Trimming exists to remove outliers without favouring a direction. Cutting only the top removes exactly the slow measurements and keeps every fast one, which is a bias, not a filter.

## Approach

1. Slice from `k` to `len(s)-k`.

## Solution

```go
kept := s[k : len(s)-k]
```

## Walkthrough

On `[-100 -1 0 1 100]` with one sample trimmed per end, the correct answer is 0. The bug keeps `[-100 -1 0 1]` and reports −25 — a clean, symmetric dataset pulled a quarter of the way to the floor.

## Pitfalls

- Trimming one end on purpose "because the slow ones are noise"; that is a decision to document, not a default.
- Verifying only with a dataset that has an outlier at one end, where both versions agree.
- Trimming production latency at all — the slow requests are the product.
