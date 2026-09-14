# Ingest Queue Backpressure

## Intuition

The `select`/`default` idiom is only half of a load shedder. The other half is the buffer size — and a buffer sized to the incoming batch guarantees the send always succeeds, so the shedding branch is unreachable no matter how carefully it is written.

## Approach

1. Ask when `queue <- doc` can fail: only when the buffer is full.
2. The buffer is `len(docs)`, and the loop sends at most `len(docs)` documents.
3. Size the buffer by the queue's real capacity instead.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	queue := make(chan string, capacity)
	// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

With three documents and `capacity` 2, the buggy queue is built with room for three: all three sends succeed, `shed` stays nil, and the connector concludes the pipeline is healthy while memory quietly grows with every burst. Sized to `capacity`, the first two sends fill the buffer, the third finds it full, `default` runs, and `d3` is shed — the burst is bounded and the connector learns it immediately.

## Pitfalls

- Sizing by any input-derived quantity (`len(docs)`, `len(docs)/2`): the limit now moves with the load it is supposed to bound.
- Dropping the `default` arm to "apply real backpressure": with no reader, the call blocks forever instead of shedding.
- Clamping `capacity` after the `make` call, leaving a zero-capacity — unbuffered — queue that sheds everything.
- Counting admissions in a separate variable and ignoring the channel: then the channel is decoration, and the two can drift apart.
