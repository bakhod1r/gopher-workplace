// Package blobchecksummer — Gopher Workplace challenge.
package blobchecksummer

import "sync"

// ChecksumBlobs processes every item concurrently and returns how many succeeded
// plus the first error observed. It must return only after every goroutine has
// finished, whether that goroutine succeeded or failed.
//
// Examples:
//
//	ChecksumBlobs([]string{"a", "b"}, ok)   => 2, nil
//	ChecksumBlobs([]string{"a", "bad"}, f)  => 1, errFailed
//	ChecksumBlobs(nil, ok)                  => 0, nil
func ChecksumBlobs(blobs []string, checksum func(string) error) (int, error) {
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		done     int
		firstErr error
	)

	for _, item := range blobs {
		wg.Add(1)
		// CHANGE CODE BELOW THIS LINE
		go func(item string) {
			err := checksum(item)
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
