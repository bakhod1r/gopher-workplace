# Job Queue Idle Watchdog

## Intuition

Two knobs decide the behaviour: *when* the timer is armed and *whether* the timeout arm exists at all. Resetting after each job turns a total deadline into an idle deadline. A nil channel makes the arm vanish, so "watchdog off" needs no second code path.

## Approach

1. If `idle > 0`, create the timer and set `expiry = timer.C`; otherwise leave `expiry` nil.
2. Loop on a `select` over `jobs` (comma-ok) and `expiry`.
3. On a job: append, then `Stop`, drain if it had already fired, and `Reset(idle)`.
4. On close return `false`; on expiry return `true`.

## Solution

```go
func WatchQueue(jobs <-chan string, idle time.Duration) (processed []string, timedOut bool) {
	var (
		timer  *time.Timer
		expiry <-chan time.Time
	)
	if idle > 0 {
		timer = time.NewTimer(idle)
		defer timer.Stop()
		expiry = timer.C
	}

	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				return processed, false
			}
			processed = append(processed, job)
			if timer != nil {
				if !timer.Stop() {
					<-timer.C
				}
				timer.Reset(idle)
			}
		case <-expiry:
			return processed, true
		}
	}
}
```

## Walkthrough

With an 80ms budget and five jobs arriving 10ms apart, each job resets the timer, so the run takes 50ms and never times out even though only the *gaps* were ever under 80ms. With the watchdog disabled, `expiry` is nil: that arm can never become ready, `select` waits only on `jobs`, and a job arriving after 60ms of silence is still processed.

## Pitfalls

- `timer.Reset` without the Stop-and-drain dance: a timer that already fired leaves a value in `C`, and the next `select` sees a stale expiry immediately.
- Creating the timer once, outside the loop, and never resetting it — that is a total deadline and it kills healthy busy queues.
- `case <-time.After(idle)` inside the loop: a fresh timer per iteration, each held until it fires. It looks tidy and leaks under load.
- Writing two nearly identical loops for enabled and disabled mode instead of letting a nil channel remove the arm.
