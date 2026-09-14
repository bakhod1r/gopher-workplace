# Tick Collapse

## Intuition

`for v := range src { out <- v }` is a *queue*: every reading waits its turn, and the producer waits behind the consumer. For an event stream that is correct. For a gauge it is doubly wrong — the producer is throttled to the consumer's speed, and what the consumer eventually receives is ancient.

The shape that fits a level is a one-slot conflating buffer held in local variables. Keep `latest` and a flag saying whether anything is pending, then let `select` race two things: a new reading arriving (overwrite `latest`) and the consumer becoming ready (hand `latest` over). A send *as a select arm* only fires when the other side is ready, which is precisely the "publish if someone is listening, otherwise keep the newest" policy.

Note this is the mirror of a drop-oldest queue: here the newest reading overwrites the pending one, so the drop happens at the *old* end with a buffer of exactly one.

## Approach

1. Hold the most recent reading in `latest`, with `have` marking whether one is pending.
2. With nothing pending, block on `<-src`.
3. With something pending, `select` on receiving a newer reading versus sending `latest`.
4. When `src` closes with a pending reading, deliver it, then return so the deferred `close(out)` fires.

## Solution

```go
var latest int
var have bool
for {
	if !have {
		v, ok := <-src
		if !ok {
			return
		}
		latest, have = v, true
		continue
	}
	select {
	case v, ok := <-src:
		if !ok {
			out <- latest
			return
		}
		latest = v
	case out <- latest:
		have = false
	}
}
```

## Walkthrough

- The keep-up cases pass with the bug — when the consumer is as fast as the producer, queueing and conflating are indistinguishable.
- `TestSlowConsumerNeverHoldsUpTheProducer` is the discriminator: 200_000 readings against a consumer that sleeps a millisecond per reading. The buggy version pins the producer for the whole run, and the bounded wait reports it instead of hanging.
- Three separate properties are asserted — the producer finished, fewer than a tenth of the readings were delivered, and the last value is exactly `readings-1` — so neither "deliver everything" nor "drop everything" passes.
- Strict monotonicity catches an implementation that hands over a stale `latest` after a newer one has arrived.
- The `readings == 0` case pins termination: `src` closing with nothing pending must still close `out` and deliver nothing.

## Pitfalls

- Blocking sends for gauge data — the defect here.
- Buffering `out` instead of conflating: the backlog is bounded, and every reading in it is still stale.
- Forgetting the final delivery on close: the consumer's last known level is then permanently one reading behind.
- Sending `latest` again after it has been delivered: the flag is what prevents publishing the same level twice.
