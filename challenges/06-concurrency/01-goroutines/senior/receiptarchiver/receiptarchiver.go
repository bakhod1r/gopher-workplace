// Package receiptarchiver — Gopher Workplace challenge.
package receiptarchiver

import "sync"

// ArchiveReceipts processes every item concurrently and returns how many succeeded
// plus the first error observed. It must return only after every goroutine has
// finished, whether that goroutine succeeded or failed.
//
// Examples:
//
//	ArchiveReceipts([]string{"a", "b"}, ok)   => 2, nil
//	ArchiveReceipts([]string{"a", "bad"}, f)  => 1, errFailed
//	ArchiveReceipts(nil, ok)                  => 0, nil
func ArchiveReceipts(receipts []string, archive func(string) error) (int, error) {
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		done     int
		firstErr error
	)

	for _, item := range receipts {
		wg.Add(1)
		// CHANGE CODE BELOW THIS LINE
		go func(item string) {
			err := archive(item)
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
