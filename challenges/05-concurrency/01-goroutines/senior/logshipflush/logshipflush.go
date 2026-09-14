// Package logshipflush — Gopher Workplace challenge.
package logshipflush

import "sync"

// FlushBatches processes every item concurrently and returns how many succeeded
// plus the first error observed. It must return only after every goroutine has
// finished, whether that goroutine succeeded or failed.
//
// Examples:
//
//	FlushBatches([]string{"a", "b"}, ok)   => 2, nil
//	FlushBatches([]string{"a", "bad"}, f)  => 1, errFailed
//	FlushBatches(nil, ok)                  => 0, nil
func FlushBatches(batches []string, ship func(string) error) (int, error) {
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		done     int
		firstErr error
	)

	for _, item := range batches {
		wg.Add(1)
		// CHANGE CODE BELOW THIS LINE
		go func(item string) {
			err := ship(item)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			done++
			wg.Done()
		}(item)
		// CHANGE CODE ABOVE THIS LINE
	}

	wg.Wait()
	return done, firstErr
}
