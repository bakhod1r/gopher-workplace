# Pool Reuse

## Intuition

`sync.Pool.Put` is a handover. The moment it returns, any other goroutine may `Get` that exact buffer and start appending into it — and your local `buf` variable still points at the same backing array. Reading from it afterwards is reading memory that now belongs to somebody else.

`string(buf)` is the read. The conversion copies the bytes when it executes, not when the buffer was filled, so the corruption is a genuine race between one goroutine's `slicebytetostring` and another's `slicecopy` — which is exactly what the detector prints.

The rule is one line long: finish with the object, *then* return it. Anything derived from the buffer that is not an independent copy still counts as "not finished".

## Approach

1. Convert to `string` first — that allocates a fresh, independent string.
2. Then `Put` the buffer back for the next receipt.
3. Order matters and nothing else does: the pooling, the capacity, and the `buf[:0]` reset are all fine.

## Solution

```go
// Package poolreuse — Gopher Workplace challenge.
package poolreuse

import "sync"

// bufPool recycles the render buffers so a receipt run does not allocate one
// byte slice per receipt.
var bufPool = sync.Pool{
	New: func() any { return make([]byte, 0, 128) },
}

// RenderReceipts renders one receipt line per order, in order position, using
// pooled buffers. A buffer belongs to the goroutine that took it until that
// goroutine is completely finished with it.
//
// Examples:
//
//	RenderReceipts([]string{"o1"}, 1) => ["receipt:o1"]
//	RenderReceipts(nil, 4)            => []
//	RenderReceipts([]string{"o1"}, 0) => []
func RenderReceipts(orders []string, workers int) []string {
	if len(orders) == 0 || workers <= 0 {
		return nil
	}

	receipts := make([]string, len(orders))
	var wg sync.WaitGroup

	chunk := (len(orders) + workers - 1) / workers
	for start := 0; start < len(orders); start += chunk {
		end := start + chunk
		if end > len(orders) {
			end = len(orders)
		}

		wg.Add(1)
		go func(base int, part []string) {
			defer wg.Done()
			for i, order := range part {
				buf := bufPool.Get().([]byte)
				buf = append(buf[:0], "receipt:"...)
				buf = append(buf, order...)
				receipts[base+i] = string(buf)
				bufPool.Put(buf)
			}
		}(start, orders[start:end])
	}

	wg.Wait()
	return receipts
}
```

## Walkthrough

- `single_worker` renders 500 receipts correctly with the bug in place. With one goroutine, the buffer it puts back is the buffer it gets again — no other owner exists, so returning it early is harmless.
- `TestRenderReceiptsUnderLoad` renders 200,000 orders with up to 32 workers over the shared pool. Under `-race` the detector reports the new owner's `slicecopy` against the previous owner's `slicebytetostring` — the clearest possible statement of "you read a buffer you had already given away".
- Without the detector the symptom is a receipt carrying another order's number: plausible-looking output, wrong customer, discovered by an auditor.
- Swapping the two lines is the whole fix. `string(buf)` copies the bytes into a new string, after which the buffer holds nothing anyone cares about and can be recycled.

## Pitfalls

- `defer bufPool.Put(buf)` inside the loop. It fixes the ordering by accident and keeps every buffer of the whole range alive until the goroutine returns — the pool then never recycles anything within a worker.
- Keeping any slice of the buffer after `Put` — `buf[8:]`, a `[]byte` stored in a struct, an `unsafe` string header. All of them are still pointing at memory with a new owner.
- Putting back a buffer that has grown enormously. `sync.Pool` will happily cache a 10 MB buffer forever; cap what you return if the sizes vary wildly.
- Assuming `sync.Pool` synchronises your access to the object. It synchronises the handover; what you do with the object afterwards is your problem.
- Removing the pool entirely because "allocation is cheap". It is, until it is 200,000 allocations in a hot loop; the pattern is fine, the ownership was not.
