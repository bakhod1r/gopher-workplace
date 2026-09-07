# Webhook Delivery Spill

## Intuition

A `select` with one send case and nothing else is a blocking send with extra syntax. The `default` arm is what turns "put this on the queue" into "put this on the queue *if there is room*", and it is also where the spill policy lives.

## Approach

1. Read the `select`: one case, no `default`, so a full queue parks the handler.
2. Add a `default` arm.
3. Record the delivery in `spilled` there, preserving input order.

## Solution

```go
	for _, delivery := range deliveries {
		select {
		case queue <- delivery:
			accepted = append(accepted, delivery.ID)
		// CHANGE CODE BELOW THIS LINE
		default:
			spilled = append(spilled, delivery.ID)
			// CHANGE CODE ABOVE THIS LINE
		}
	}
```

## Walkthrough

Capacity 2 and a burst of three. `d1` and `d2` fill the buffer and are accepted. `d3` finds no room: the buggy handler parks on that send until a worker drains something, so the HTTP request hangs and, under a real burst, every handler goroutine ends up stuck the same way. With the `default` arm, `d3` is spilled instantly and the handler returns — the sweeper will retry it. With an unbuffered queue and no worker waiting, the very first send is not ready and everything spills, which is the correct reading of "no capacity".

## Pitfalls

- Adding a `time.After` arm instead of `default`: bounded, but it still adds latency to every saturated request.
- Checking `len(queue) < cap(queue)` before sending — a race with the workers, and it can still block.
- Spilling by dropping the delivery entirely; the dead-letter list is what makes the shed recoverable.
- Growing the queue to make spilling rare, which just moves the failure to memory pressure.
