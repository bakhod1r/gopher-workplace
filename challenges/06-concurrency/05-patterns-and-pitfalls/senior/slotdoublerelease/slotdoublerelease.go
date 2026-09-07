// Package slotdoublerelease — Gopher Workplace challenge.
package slotdoublerelease

import "sync"

// ResizeImages resizes every image using a fixed pool of render slots and
// returns the resized keys in input order together with the number of images
// the renderer rejected.
//
// A slot is a token taken from the pool and given back when the work is done.
// The pool channel has headroom in its buffer for operational reasons, so
// returning a token twice does not block — it quietly enlarges the pool.
//
// Examples:
//
//	ResizeImages(["a" "b"], 2, resize)     => ["sm:a" "sm:b"], 0
//	ResizeImages(["bad-a"], 2, resize)     => [""], 1
//	ResizeImages(nil, 2, resize)           => [], 0
func ResizeImages(keys []string, limit int, resize func(slot int, key string) (string, error)) ([]string, int) {
	if len(keys) == 0 {
		return []string{}, 0
	}
	if limit < 1 {
		limit = 1
	}

	// Headroom in the buffer so operators can add slots at run time.
	pool := make(chan int, limit*4)
	for i := 0; i < limit; i++ {
		pool <- i
	}

	out := make([]string, len(keys))

	var mu sync.Mutex
	rejected := 0

	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key string) {
			defer wg.Done()

			slot := <-pool
			defer func() { pool <- slot }()

			small, err := resize(slot, key)
			if err != nil {
				mu.Lock()
				rejected++
				mu.Unlock()
				// CHANGE CODE BELOW THIS LINE
				pool <- slot
				return
				// CHANGE CODE ABOVE THIS LINE
			}
			out[i] = small
		}(i, key)
	}
	wg.Wait()

	return out, rejected
}
