// Package uploadsemaphore — Gopher Workplace challenge.
package uploadsemaphore

import "sync"

// UploadAssets uploads every asset, keeping at most limit uploads in flight so
// the CDN's per-account connection cap is never breached, and returns each
// asset's URL in input order. A limit of zero or less means unlimited.
//
// Examples:
//
//	UploadAssets(["a" "b"], 1, upload) => ["cdn:a" "cdn:b"]
//	UploadAssets(["a"], 5, upload)     => ["cdn:a"]
//	UploadAssets(nil, 2, upload)       => []
func UploadAssets(assets []string, limit int, upload func(asset string) string) []string {
	out := make([]string, len(assets))
	if len(assets) == 0 {
		return []string{}
	}
	if limit < 1 {
		limit = len(assets)
	}

	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for i, asset := range assets {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, asset string) {
			defer wg.Done()
			// CHANGE CODE BELOW THIS LINE
			<-sem
			out[i] = upload(asset)
			// CHANGE CODE ABOVE THIS LINE
		}(i, asset)
	}
	wg.Wait()

	return out
}
