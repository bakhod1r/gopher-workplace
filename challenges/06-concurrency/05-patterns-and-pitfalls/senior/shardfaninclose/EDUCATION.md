# Shard Reader Fan-In Close

## Intuition

`launched.Wait()` returns as soon as the discovery loop has *started* every reader — which is microseconds after the call begins and long before any of them has finished sending. Closing `merged` at that point turns every subsequent `merged <- …` into a panic.

The two WaitGroups look interchangeable at a glance. They are not: one counts an act of creation, the other counts the work.

## Approach

1. Wait on `readers`, the group the reader goroutines actually decrement.
2. Wait on `launched` first as well, so the reader count cannot be observed as zero before the discovery loop has registered anybody — with a dynamic shard set that ordering matters.
3. Close `merged` only after both, and only from this one goroutine.

## Solution

```go
// Package shardfaninclose — Gopher Workplace challenge.
package shardfaninclose

import (
	"sort"
	"sync"
)

// CollectSamples fans a set of shard readers into one merged channel and
// returns every sample they produced, sorted.
//
// Two WaitGroups are in play: one that tracks the readers being launched, and
// one that tracks the readers themselves. Only one of them says when the
// merged channel may be closed.
//
// Examples:
//
//	CollectSamples({"a": [1 2]}, render)         => ["a=1" "a=2"]
//	CollectSamples({"a": [1], "b": [2]}, render) => ["a=1" "b=2"]
//	CollectSamples(nil, render)                  => []
func CollectSamples(shards map[string][]int, render func(shard string, value int) string) []string {
	out := []string{}
	if len(shards) == 0 {
		return out
	}

	merged := make(chan string)

	var launched sync.WaitGroup
	var readers sync.WaitGroup

	launched.Add(1)
	go func() {
		defer launched.Done()
		for shard, values := range shards {
			readers.Add(1)
			go func(shard string, values []int) {
				defer readers.Done()
				for _, v := range values {
					merged <- render(shard, v)
				}
			}(shard, values)
		}
	}()

	go func() {
		launched.Wait()
		readers.Wait()
		close(merged)
	}()

	for sample := range merged {
		out = append(out, sample)
	}

	sort.Strings(out)
	return out
}
```

## Walkthrough

- The small cases are a coin toss that usually lands the right way up: with one or two samples the readers often finish before the launcher's `Wait` is even scheduled, so the tests pass and the defect hides.
- `TestCollectSamplesWaitsForEveryReader` merges 3 200 samples from 16 shards. The broken version closes `merged` while sixteen readers are mid-stream, and the run dies with `panic: send on closed channel` — deterministic, and exactly the production symptom.
- With the fix, `readers.Wait()` blocks until the last reader has sent its last sample and returned, so the close happens when the writers are genuinely gone.
- `no_shards` never reaches the closer at all: the guard returns first, so there is no channel to close.

## Pitfalls

- "Fixing" it by recovering from the panic: the samples are still lost, and now silently.
- Waiting on `readers` alone: with a dynamic shard set the counter can be zero before the launcher has added anybody, so the close fires immediately. Both waits, in order.
- Moving `readers.Add(1)` inside the reader goroutine: the same early-zero race, one level deeper.
- Buffering `merged`: the panic becomes intermittent instead of reliable, which makes it far harder to diagnose.
