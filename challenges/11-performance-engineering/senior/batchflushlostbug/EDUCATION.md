# The Tail Of Every Stream Disappears

## Intuition

`Close` is where a buffered writer makes good on everything it deferred. Clearing the buffer performs the bookkeeping of a flush without the flush, so the records still in it are dropped without a trace.

## Approach

1. Call the existing `flush`, which already handles the empty case and resets the buffer.

## Solution

```go
b.flush()
```

## Walkthrough

With size 3 and four records, the third `Add` flushes `[a b c]` and `d` stays in the buffer. `Close` should write `[d]`; the buggy version discards it. `flush` already returns early when the buffer is empty, so both the clean-boundary case and the double-`Close` case fall out for free — which is a good reason to reuse it rather than inlining a write here.

## Pitfalls

- `Close` that flushes but does not reset, so a second `Close` writes the last batch twice.
- Relying on a deferred `Close` whose error is discarded; a flush at close is exactly when a write error is most likely and most costly.
- Timer-based flushes with no flush at shutdown — the same loss, just harder to reproduce.
