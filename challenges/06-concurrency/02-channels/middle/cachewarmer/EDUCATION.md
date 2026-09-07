# Edge Cache Warmer

## Intuition

Fan-out is easy; fan-in is where pipelines deadlock. N workers send into one channel, so *nobody* can close it alone — and if the goroutine that must drain it is instead blocked waiting for the workers, everything stops. The fix is a dedicated closer goroutine and a caller that drains.

## Approach

1. Build the unique key list with a `seen` map; return an empty map if there is nothing to do.
2. Clamp `workers` into `[1, len(unique)]`.
3. Start workers that `range jobs` and send `entry{key, load(key)}` on `results`.
4. Start one goroutine that feeds `jobs`, closes it, `wg.Wait()`s, then closes `results`.
5. `range results` in the caller, writing the map.

## Solution

```go
type entry struct {
	key   string
	value string
}

func WarmKeys(keys []string, workers int, load func(key string) string) map[string]string {
	warmed := make(map[string]string)

	unique := make([]string, 0, len(keys))
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		if !seen[k] {
			seen[k] = true
			unique = append(unique, k)
		}
	}
	if len(unique) == 0 {
		return warmed
	}

	if workers < 1 {
		workers = 1
	}
	if workers > len(unique) {
		workers = len(unique)
	}

	jobs := make(chan string)
	results := make(chan entry)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range jobs {
				results <- entry{key: k, value: load(k)}
			}
		}()
	}

	go func() {
		for _, k := range unique {
			jobs <- k
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for e := range results {
		warmed[e.key] = e.value
	}
	return warmed
}
```

## Walkthrough

Four keys, four workers, unbuffered channels. Each worker takes a key and blocks on `results <- ...` until the caller's `range` picks it up, so origin sees at most four concurrent loads. When `jobs` closes, each worker's `range` ends and `wg.Done()` fires; the closer wakes from `wg.Wait()` and closes `results`, which ends the caller's `range` and returns the fully populated map.

## Pitfalls

- `close(results)` inside a worker: the other workers then panic with "send on closed channel".
- Calling `wg.Wait()` on the main goroutine before draining `results` — a textbook deadlock.
- Letting workers write the map directly; that is a data race the `-race` detector will catch.
- Forgetting to dedupe: origin gets hammered with the same key and the map is right by accident.
