# Requests Exactly On A Bucket Edge Land In The Wrong Bucket

## Intuition

The documented convention is an inclusive upper edge: bucket `i` covers everything up to and including `bounds[i]`. A strict `<` implements an exclusive edge instead, so every value that equals an edge is pushed one bucket up.

## Approach

1. Compare with `<=`.

## Solution

```go
if v <= b {
```

## Walkthrough

With `bounds == [10]` and the value 10, the correct index is 0. The buggy `10 < 10` is false, the loop finds no bucket, and `idx` stays at the overflow value 1. Values strictly inside a bucket behave identically under both operators, which is why a fixture of random-looking numbers never catches this and a fixture drawn from a timing-out service catches it immediately.

## Pitfalls

- Documenting `(prev, b]` and implementing `[prev, b)`; the comment is as much a part of the contract as the code.
- Linear scanning of large bound sets when `sort.SearchInt64s` gives the same answer in log time — and has its own inclusive/exclusive subtlety.
- Dropping values above the last edge instead of counting them, which makes the histogram silently lose the tail.
