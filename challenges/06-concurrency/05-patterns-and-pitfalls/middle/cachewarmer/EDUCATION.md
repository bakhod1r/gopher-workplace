# CDN Cache Warmer

## Intuition

Two ways exist to keep a `seen` map safe: put a mutex around it, or give it to exactly one goroutine. Confinement is the better answer whenever the work can be arranged as a stage, because the map then has no concurrent access at all — and the stage boundary is a channel you already needed.

## Approach

1. Return an empty report for no keys; floor `workers` at 1.
2. Stage 1 — generator: send every key on `requested`, `select`ing on `done`; `defer close(requested)`.
3. Stage 2 — dedupe: own a `map[string]bool` and a `duplicates` counter; forward first sightings on `unique`, count repeats; `defer close(unique)`.
4. Stage 3 — pool: `workers` goroutines ranging `unique`, each appending `warm(key)` under one mutex.
5. Wait for the dedupe stage and the pool, then sort and build the report.

## Solution

```go
func WarmCache(done <-chan struct{}, keys []string, workers int, warm func(key string) string) WarmReport {
	warmed := []string{}
	if len(keys) == 0 {
		return WarmReport{Warmed: warmed}
	}
	if workers < 1 {
		workers = 1
	}

	requested := make(chan string)
	go func() {
		defer close(requested)
		for _, key := range keys {
			select {
			case <-done:
				return
			case requested <- key:
			}
		}
	}()

	unique := make(chan string)
	duplicates := 0

	var dedupe sync.WaitGroup
	dedupe.Add(1)
	go func() {
		defer dedupe.Done()
		defer close(unique)

		seen := make(map[string]bool, len(keys))
		for key := range requested {
			if seen[key] {
				duplicates++
				continue
			}
			seen[key] = true
			select {
			case <-done:
				return
			case unique <- key:
			}
		}
	}()

	var mu sync.Mutex
	var pool sync.WaitGroup
	for w := 0; w < workers; w++ {
		pool.Add(1)
		go func() {
			defer pool.Done()
			for key := range unique {
				entry := warm(key)
				mu.Lock()
				warmed = append(warmed, entry)
				mu.Unlock()
			}
		}()
	}

	dedupe.Wait()
	pool.Wait()

	sort.Strings(warmed)
	return WarmReport{Warmed: warmed, Duplicates: duplicates}
}
```

## Walkthrough

Nine hundred requested keys covering three hundred unique ones flow through the dedupe stage one at a time. The stage sees every key, so its count is exact, and only 300 keys ever reach the pool — the `warm` call counter in the test proves the origin is hit exactly 300 times.

Downstream of the dedupe stage the work is embarrassingly parallel, so eight warmers share `unique` and append their results under a short-lived mutex. `dedupe.Wait()` before reading `duplicates` is what makes that plain `int` safe: the wait establishes the happens-before edge, so no atomic is required.

## Pitfalls

- Sharing the `seen` map with the warmer pool: concurrent map access, and Go aborts the process rather than racing.
- Reading `duplicates` before `dedupe.Wait()`: a data race and, usually, a number that is too small.
- Deduplicating inside the workers: two workers can check the map for the same key at the same time and both fetch it.
- Forgetting `defer close(unique)`: the pool never finishes its `range` and `pool.Wait()` hangs.
