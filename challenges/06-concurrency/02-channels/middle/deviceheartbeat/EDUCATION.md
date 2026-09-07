# Fleet Heartbeat Deadline

## Intuition

Go has no "receive with timeout" operator because it does not need one: time is delivered on a channel, so a deadline is just a second `select` arm. The only subtleties are cleaning up the timer and telling "closed" apart from "empty".

## Approach

1. If `within <= 0`, do a non-blocking `select` with a `default` arm and return.
2. Otherwise create `timer := time.NewTimer(within)` and `defer timer.Stop()`.
3. `select` over the comma-ok receive from `beats` and `<-timer.C`.
4. Map closed-channel and timeout to the same `"", false` answer.

## Solution

```go
func AwaitHeartbeat(beats <-chan string, within time.Duration) (string, bool) {
	if within <= 0 {
		select {
		case id, ok := <-beats:
			if !ok {
				return "", false
			}
			return id, true
		default:
			return "", false
		}
	}

	timer := time.NewTimer(within)
	defer timer.Stop()

	select {
	case id, ok := <-beats:
		if !ok {
			return "", false
		}
		return id, true
	case <-timer.C:
		return "", false
	}
}
```

## Walkthrough

With a 50ms budget and a silent device, neither arm is ready, so the goroutine parks. 50ms later the runtime sends the time value on `timer.C`, that arm fires, and the monitor reports the device unreachable. When `dev-42` beats first, the data arm wins, `defer timer.Stop()` disarms the pending timer, and the function returns without leaving anything behind.

## Pitfalls

- `time.After(within)` in a hot loop: the timer cannot be collected until it fires, so a tight poll leaks timers for the whole duration.
- Skipping comma-ok: a closed `beats` channel is permanently ready and would report `("", true)` forever.
- Treating `within <= 0` with `time.NewTimer(0)` — it works, but it allocates and yields to the scheduler where `default` is free and instant.
- Assuming the timeout arm wins when both are ready; the runtime picks at random, which is why the closed and timed-out cases must return the same thing.
