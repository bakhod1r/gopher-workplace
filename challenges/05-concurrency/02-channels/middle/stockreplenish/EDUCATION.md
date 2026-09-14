# Replenishment Pipeline

## Intuition

A pipeline is function composition where the glue is a channel instead of a return value. If every stage has the identical shape — channel in, new channel out, closes what it made — then chaining them is a `for` loop over the stage list.

## Approach

1. Write `applyStage`: create `out`, spawn a goroutine that `range`s `in`, sends `stage(v)`, and `defer close(out)`.
2. Fold: start with `current := skus` and reassign `current = applyStage(current, stage)` per stage.
3. With zero stages, run one identity stage so the returned channel is owned by this function.

## Solution

```go
func ReplenishPipeline(skus <-chan string, stages ...func(sku string) string) <-chan string {
	current := skus

	for _, stage := range stages {
		current = applyStage(current, stage)
	}

	if len(stages) == 0 {
		return applyStage(current, func(sku string) string { return sku })
	}
	return current
}

func applyStage(in <-chan string, stage func(sku string) string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)
		for sku := range in {
			out <- stage(sku)
		}
	}()

	return out
}
```

## Walkthrough

With two stages there are three channels and two goroutines. `a` enters stage 1 and is handed to stage 2; because the links are unbuffered, stage 1 can only accept `b` once stage 2 has taken `a` — order is preserved and memory stays bounded, yet both stages are busy at once. `close(skus)` ends stage 1's `range`, its deferred close ends stage 2's, and the consumer's `range` finishes.

## Pitfalls

- `return skus` for the empty-stage case: the caller then holds a channel closed by someone else, and the "who closes" contract breaks.
- Reusing one output channel for all stages instead of one per link — values would loop back into the wrong stage.
- Capturing the loop variable in a pre-Go 1.22 style closure; here `stage` is passed as an argument, which sidesteps the question entirely.
- Buffering links "for speed": it hides backpressure without changing the throughput of the slowest stage.
