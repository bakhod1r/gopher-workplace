# Paged Export Fetcher

## Intuition

Two counts must agree: how many values the producers send, and how many the collector receives. The workers send one page per cursor. The collector loops `workers` times. Those are only equal by coincidence — and the coincidence is exactly the case a small test would cover.

## Approach

1. Count the sends: one per cursor, so `len(cursors)`.
2. Read the collection loop bound: `workers`.
3. Change the bound to `len(cursors)`.

## Solution

```go
	bodies := make([]string, len(cursors))
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i < len(cursors); i++ {
		// CHANGE CODE ABOVE THIS LINE
		p := <-pages
		bodies[p.index] = p.body
	}
```

## Walkthrough

Three cursors, two workers. The pool fetches all three pages and deposits all three into the buffered channel. The collector receives two of them, fills two slots, and returns — the third body is still in the channel and its slot in the output is an empty string. Nothing blocks, nothing panics, and the export file quietly ships with a blank page. Looping `len(cursors)` times receives every page, and the index tag puts each one in the right slot.

## Pitfalls

- Sizing by `workers` anywhere in a fan-in collector: the worker count is a concurrency limit, never a result count.
- Switching to `range pages` without a closer goroutine: the loop then waits for a close that never comes.
- Testing only with `workers >= len(cursors)`, where the two bounds happen to coincide and the bug is invisible.
- Making `pages` unbuffered to "surface" the problem: the leftover worker blocks for ever instead, trading a wrong file for a leak.
