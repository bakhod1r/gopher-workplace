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
				// CHANGE CODE BELOW THIS LINE
				bufPool.Put(buf)
				receipts[base+i] = string(buf)
				// CHANGE CODE ABOVE THIS LINE
			}
		}(start, orders[start:end])
	}

	wg.Wait()
	return receipts
}
