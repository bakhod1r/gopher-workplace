// Package cacheloadlock — Gopher Workplace challenge.
package cacheloadlock

import "sync"

// WarmProfiles fills the profile cache for every requested user ID using a
// pool of loaders. A key that is already cached is not loaded again, so the
// origin sees each ID at most once.
//
// The cache map is guarded by one mutex, and the lookup helper takes that
// mutex itself.
//
// Examples:
//
//	WarmProfiles(["u1" "u2"], 2, load) => {"u1":"p:u1" "u2":"p:u2"}
//	WarmProfiles(["u1" "u1"], 2, load) => {"u1":"p:u1"}
//	WarmProfiles(nil, 2, load)         => {}
func WarmProfiles(ids []string, workers int, load func(id string) string) map[string]string {
	profiles := make(map[string]string)
	if len(ids) == 0 {
		return profiles
	}
	if workers < 1 {
		workers = 1
	}

	var mu sync.Mutex

	// cached reports whether an ID is already in the cache. It takes the lock
	// itself, because callers elsewhere in the package use it unlocked.
	cached := func(id string) bool {
		mu.Lock()
		defer mu.Unlock()
		_, ok := profiles[id]
		return ok
	}

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, id := range ids {
			jobs <- id
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				// CHANGE CODE BELOW THIS LINE
				mu.Lock()
				if cached(id) {
					mu.Unlock()
					continue
				}
				profile := load(id)
				profiles[id] = profile
				mu.Unlock()
				// CHANGE CODE ABOVE THIS LINE
			}
		}()
	}
	wg.Wait()

	return profiles
}
