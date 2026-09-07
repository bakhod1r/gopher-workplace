# The Backfill That Never Runs

## Intuition

Strict priority is a fairness policy only while the high queue occasionally runs dry — an assumption about *load*, not about the code. Under saturation the fallback branch is unreachable, so the low queue's share collapses to zero and stays there. A ratio makes the guarantee independent of load: reserve the slot rather than hoping for a gap.

## Approach

1. Decide the source from the slot index: every `LowEvery`-th slot belongs to the low queue.
2. On a reserved slot, take from low, falling back to high if low is empty.
3. On every other slot, take from high, falling back to low.
4. Stop only when both takes fail.

## Solution

```go
// Package prioritydrain — Gopher Workplace challenge.
package prioritydrain

// Job is one queued unit of work.
type Job struct {
	ID       int
	Priority string
}

// LowEvery is the fairness ratio: one slot in every LowEvery served must go to
// the low queue whenever it has work. Interactive traffic sits on the high
// queue and bulk backfill on the low one, and the backfill is what starves:
// during a replay the high queue is never empty, so "serve high first" is
// indistinguishable from "never serve low".
const LowEvery = 4

// Serve drains at most budget jobs across the two queues and reports how many
// came from each. It stops early only when both queues are empty.
//
// Examples:
//
//	Serve(saturated high, filled low, 100_000) => 75_000 high, 25_000 low
//	Serve(empty high, filled low, 8)           => 0 high, 8 low
//	Serve(empty, empty, 8)                     => 0, 0
func Serve(high, low <-chan Job, budget int, run func(Job)) (int, int) {
	highDone, lowDone := 0, 0

	for served := 0; served < budget; served++ {
		var job Job
		var ok bool

		if (served+1)%LowEvery == 0 {
			job, ok = take(low)
			if !ok {
				job, ok = take(high)
			}
		} else {
			job, ok = take(high)
			if !ok {
				job, ok = take(low)
			}
		}

		if !ok {
			break
		}
		run(job)
		if job.Priority == "low" {
			lowDone++
		} else {
			highDone++
		}
	}

	return highDone, lowDone
}

// take pulls one job from q without blocking.
func take(q <-chan Job) (Job, bool) {
	select {
	case job, open := <-q:
		if !open {
			return Job{}, false
		}
		return job, true
	default:
		return Job{}, false
	}
}
```

## Walkthrough

- `TestServeUnderSaturation` fills both queues with 100,000 jobs, so `take(high)` never fails.
- The defect's fallback to `low` is therefore dead code: the run serves 100,000 high jobs and zero low ones.
- With the reserved slot, every fourth iteration takes from low, giving exactly 25,000 low and 75,000 high.
- `only_low` shows the fallback still matters: with the high queue empty, every slot goes to low rather than idling.

## Pitfalls

- The defect: strict priority starves the low queue whenever the high queue stays non-empty. Fix: reserve one slot in every `LowEvery`.
- Relying on `select`'s randomness for fairness — it is uniform, not weighted, and gives no ratio guarantee.
- Reserving the slot but not falling back, which idles the drain when the reserved queue is empty.
- Testing a scheduler only at low load, where every policy looks fair.
