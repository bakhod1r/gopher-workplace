# Sensor Calibration Bridge

## Intuition

An unbuffered channel is a rendezvous between two goroutines. The buggy code asks one goroutine to be both parties: it blocks on the first send, and the receiver loop that would have unblocked it is on the next line — unreachable forever.

## Approach

1. Recognise the shape: sends and receives in the same goroutine over an unbuffered channel.
2. Move the producing half — the send loop *and* the close — onto its own goroutine.
3. Leave the consuming `range` on the caller's goroutine so the function still returns the result.

## Solution

```go
	bridge := make(chan int)

	// CHANGE CODE BELOW THIS LINE
	go func() {
		for _, raw := range readings {
			bridge <- calibrate(raw)
		}
		close(bridge)
	}()
	// CHANGE CODE ABOVE THIS LINE

	var calibrated []int
	for value := range bridge {
		calibrated = append(calibrated, value)
	}
```

## Walkthrough

With readings `1,2,3` the buggy version evaluates `calibrate(1)` and parks on `bridge <- 11` — no receiver exists, so the `range` below is never reached and the call never returns. Once the producer runs on its own goroutine, each send pairs with the caller's receive: 11, 12, 13 cross the bridge one at a time, in order, then `close(bridge)` ends the `range`. With no readings, the goroutine closes immediately and the loop yields `nil`.

## Pitfalls

- `make(chan int, len(readings))`: the function returns, and the bridge is now a queue with no backpressure — the historian can fall arbitrarily far behind.
- Spawning a goroutine per send: order is lost, and the close races the sends.
- Putting the `range` in the goroutine instead: the function returns before the results are collected.
- Leaving `close(bridge)` on the caller's side, where it runs before the producer has sent anything.
