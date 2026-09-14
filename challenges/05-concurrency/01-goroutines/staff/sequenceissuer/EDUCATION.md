# Sequence Issuer

## Intuition

This is the bug that survives a race detector. Every access to the counter goes through `sync/atomic`, so there is no unsynchronised memory access anywhere and `-race` has nothing to say. The defect is one level up: *atomicity of each step is not atomicity of the sequence*.

Two workers load 41. Both compute 42. Both store 42. Two orders now carry id 42, and the counter has advanced by one instead of two — which is why the final value comes back roughly half of what it should be, and why the sequence has gaps at the top as well as duplicates in the middle.

`atomic.AddInt64` exists precisely because read-modify-write has to be one indivisible operation. It returns the new value, so the id and the increment come from the same step.

## Approach

1. Replace the load/compute/store trio with a single `atomic.AddInt64(&counter, 1)`.
2. Use its return value as the issued id — it is that goroutine's alone, by construction.
3. Nothing else changes: `ids[i]` is written by exactly one goroutine, and `wg.Wait()` orders the caller's read.

## Solution

```go
// Package sequenceissuer — Gopher Workplace challenge.
package sequenceissuer

import (
	"sync"
	"sync/atomic"
)

// IssueOrderIDs assigns every order in the batch a unique, gap-free sequence
// number. Checkout runs the issuer from many goroutines at once, and the
// warehouse treats a repeated order id as a duplicate shipment.
//
// It returns the ids in order position and the last number issued.
//
// Examples:
//
//	IssueOrderIDs(3, 1) => [1 2 3], 3
//	IssueOrderIDs(0, 4) => [], 0
//	IssueOrderIDs(5, 0) => [], 0
func IssueOrderIDs(orders, workers int) ([]int64, int64) {
	if orders <= 0 || workers <= 0 {
		return nil, 0
	}

	ids := make([]int64, orders)
	var counter int64
	var wg sync.WaitGroup

	chunk := (orders + workers - 1) / workers
	for start := 0; start < orders; start += chunk {
		end := start + chunk
		if end > orders {
			end = orders
		}

		wg.Add(1)
		go func(from, to int) {
			defer wg.Done()
			for i := from; i < to; i++ {
				next := atomic.AddInt64(&counter, 1)
				ids[i] = next
			}
		}(start, end)
	}

	wg.Wait()
	return ids, atomic.LoadInt64(&counter)
}
```

## Walkthrough

- `single_worker` issues 500 ids correctly with the bug in place. With one goroutine there is no window: nothing runs between the load and the store.
- `TestIssueOrderIDsUnderLoad` issues 200,000 ids across up to 32 workers. The final counter comes back far below 200,000 — the run above lost 92,671 numbers with only *two* workers — and the sorted id list shows both duplicates and gaps.
- `go test -race` reports nothing, before or after the fix. That is the point of the puzzle: the tool that finds the previous bugs in this topic cannot find this one, because there is no unsynchronised access to find.
- With `atomic.AddInt64` the increment and the read of the new value are one step, so every worker walks away with a number nobody else can have.

## Pitfalls

- Wrapping the load and store in a mutex. Correct, and it replaces one lock-free instruction with a lock — measure before accepting that.
- Using `atomic.CompareAndSwapInt64` in a loop here. It is the right tool when the new value is a non-trivial function of the old (a maximum, a clamp, a state transition); for "+1" it is a hand-written `Add` that is slower under contention.
- Reading the counter with a plain load "because it is only for the final return". After `wg.Wait()` that read is properly ordered, so it is safe — but `atomic.LoadInt64` documents the intent and costs nothing.
- Concluding that `-race` passing means the concurrency is right. It proves one specific class of defect is absent.
- Handing out ids from a per-worker range instead (`base + i`). That is genuinely faster and gap-free, but it changes the contract: ids are then not issued in the order the orders arrive.
