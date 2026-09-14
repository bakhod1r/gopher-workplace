// Package uploadsemaphore — Gopher Workplace challenge.
package uploadsemaphore

import "sync"

// UploadAll uploads every file and returns the number of bytes accepted. The
// object store throttles hard above a handful of parallel uploads, so at most
// limit uploads may be in flight at any instant.
//
// Examples:
//
//	UploadAll([]string{"a", "bb"}, 2, size) => 3
//	UploadAll(nil, 4, size)                 => 0
//	UploadAll([]string{"a"}, 0, size)       => 0
func UploadAll(files []string, limit int, upload func(string) int) int {
	if len(files) == 0 || limit <= 0 {
		return 0
	}

	slots := make(chan struct{}, limit)
	var mu sync.Mutex
	total := 0
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(file string) {
			defer wg.Done()

			slots <- struct{}{}
			// CHANGE CODE BELOW THIS LINE
			<-slots
			bytes := upload(file)
			// CHANGE CODE ABOVE THIS LINE

			mu.Lock()
			total += bytes
			mu.Unlock()
		}(file)
	}

	wg.Wait()
	return total
}
