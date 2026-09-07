// Package initstampede — Gopher Workplace challenge.
package initstampede

import "sync"

// LoadConfig serves the process-wide configuration to callers concurrent
// requests, loading it from the origin the first time it is needed.
//
// The load is expensive and rate-limited by the config service, so it must
// happen exactly once however many requests arrive together — the classic
// start-up stampede.
//
// It returns one value per caller; every caller sees the same configuration.
//
// Examples:
//
//	LoadConfig(1, load)  => ["cfg"]
//	LoadConfig(64, load) => 64 copies of "cfg", load called once
//	LoadConfig(0, load)  => []
func LoadConfig(callers int, load func() string) []string {
	if callers < 1 {
		return []string{}
	}

	var mu sync.Mutex
	var value string
	var loaded bool

	out := make([]string, callers)

	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			// CHANGE CODE BELOW THIS LINE
			mu.Lock()
			already := loaded
			mu.Unlock()

			if !already {
				v := load()
				mu.Lock()
				value, loaded = v, true
				mu.Unlock()
			}

			mu.Lock()
			out[i] = value
			mu.Unlock()
			// CHANGE CODE ABOVE THIS LINE
		}(i)
	}
	wg.Wait()

	return out
}
