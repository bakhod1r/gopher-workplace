// Package backupuploader — Gopher Workplace challenge.
package backupuploader

import "sync"

// UploadChunks hands every item to upload on its own goroutine and returns one
// error slot per item, in input order. It must not return until every item has
// been processed.
//
// Examples:
//
//	UploadChunks([]string{"a", "b"}, ok)    => [<nil> <nil>]
//	UploadChunks([]string{"a", "bad"}, f)   => [<nil> errRejected]
//	UploadChunks(nil, ok)                   => []
func UploadChunks(chunks []string, upload func(string) error) []error {
	errs := make([]error, len(chunks))
	var wg sync.WaitGroup

	// CHANGE CODE BELOW THIS LINE
	run := func(i int, item string) {
		wg.Add(1)
		defer wg.Done()
		errs[i] = upload(item)
	}

	for i, item := range chunks {
		go run(i, item)
	}
	// CHANGE CODE ABOVE THIS LINE

	wg.Wait()
	return errs
}
