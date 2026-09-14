# The Head Start Slot

## Intuition

A P's local run queue is FIFO, which is fair but slow for the case that matters most: a goroutine that was just unblocked usually has work to do *right now*, and its data is still warm in cache. The `runnext` slot is the scheduler's exception to fairness — one goroutine deep, always run first.

## Approach

1. `Ready` — if the slot is taken, push its occupant to the back of the queue, then store `g` in the slot.
2. `Run` — prefer the slot, clearing it as you take it; otherwise pop the front of the queue; otherwise report empty.
3. `Len` — queue length plus one when the slot is occupied.

## Solution

```go
func (p *P) Ready(g string) {
	if p.runnext != "" {
		p.queue = append(p.queue, p.runnext)
	}
	p.runnext = g
}

func (p *P) Run() (string, bool) {
	if p.runnext != "" {
		g := p.runnext
		p.runnext = ""
		return g, true
	}
	if len(p.queue) == 0 {
		return "", false
	}
	g := p.queue[0]
	p.queue = p.queue[1:]
	return g, true
}

func (p *P) Len() int {
	n := len(p.queue)
	if p.runnext != "" {
		n++
	}
	return n
}
```

## Walkthrough

Ready `g1`, `g2`, `g3` in order:

| Step | runnext | queue |
|------|---------|-------|
| Ready(g1) | g1 | [] |
| Ready(g2) | g2 | [g1] |
| Ready(g3) | g3 | [g1 g2] |

Draining gives `g3 g1 g2` — the newest first, then the older two in the order they were evicted. That is exactly the shape the real scheduler produces, and it is why a ping-pong between two goroutines over an unbuffered channel stays on one P instead of bouncing through the global queue.

The eviction detail is the one people get wrong: overwriting `runnext` without pushing the old value would silently lose a runnable goroutine. In the real runtime that is a deadlock; here it is a failing test.

## What the real runtime adds

- `runqput` takes a `next bool` — not every ready uses the slot, and the queue is a fixed 256-entry ring, not a growing slice.
- The slot and the ring are read by *other* Ps doing work-stealing, so the real code is atomic (`runqputslow`, `runqsteal`), and a stealer will not take `runnext` until it has spun briefly, on the assumption the owner is about to run it.
- Overflow spills half the local queue to the global queue, which is what keeps one P from hoarding work.

Those are the middle and senior puzzles in this topic; the ordering rule you just built is the core they all extend.
