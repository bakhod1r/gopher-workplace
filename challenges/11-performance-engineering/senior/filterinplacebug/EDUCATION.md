# The Filter That Eats The Profile

## Intuition

`entries[:0]` is the in-place filtering idiom: zero length, same array. Every `append` then writes over an element the loop has not read yet — which works, and destroys the input in the process.

## Approach

1. Allocate a fresh slice for the result.

## Solution

```go
out := make([]Entry, 0, len(entries))
```

## Walkthrough

Filtering `[{a 50} {b 1} {c 20}]` in place leaves the caller holding `[{a 50} {c 20} {c 20}]`: the first two survivors were compacted to the front and the tail was never cleaned up. The returned slice looks right; the caller's does not.

## Pitfalls

- The in-place idiom applied to a slice you did not allocate.
- Returning the compacted prefix and assuming the caller will not look at the rest.
- Testing a filter once per fixture, which never exercises the second read.
