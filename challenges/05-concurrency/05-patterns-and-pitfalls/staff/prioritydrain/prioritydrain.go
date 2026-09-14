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

		// CHANGE CODE BELOW THIS LINE
		job, ok = take(high)
		if !ok {
			job, ok = take(low)
		}
		// CHANGE CODE ABOVE THIS LINE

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
