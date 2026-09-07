# Multipart Upload Limiter

## Intuition

Worker pools and semaphores solve the same problem from opposite ends. A pool starts N goroutines and feeds them work; a semaphore starts one goroutine per item and makes them queue for N permits. When each item needs its own identity — here, its part index — the semaphore version reads more directly.

## Approach

1. Return `nil` for an empty part list; clamp `inFlight` to at least 1.
2. Create `slots` with capacity `inFlight` and an `ok []bool` sized to `parts`.
3. Per part: acquire a slot, `wg.Add(1)`, spawn a goroutine that releases the slot and records `ok[i]`.
4. `wg.Wait()`, then collect failures by walking `parts` in order.

## Solution

```go
func UploadParts(parts []string, inFlight int, upload func(part string) bool) []string {
	if len(parts) == 0 {
		return nil
	}
	if inFlight < 1 {
		inFlight = 1
	}

	slots := make(chan struct{}, inFlight)
	ok := make([]bool, len(parts))

	var wg sync.WaitGroup
	for i, part := range parts {
		slots <- struct{}{}
		wg.Add(1)

		go func(i int, part string) {
			defer wg.Done()
			defer func() { <-slots }()
			ok[i] = upload(part)
		}(i, part)
	}
	wg.Wait()

	var failed []string
	for i, part := range parts {
		if !ok[i] {
			failed = append(failed, part)
		}
	}
	return failed
}
```

## Walkthrough

Three parts, `inFlight` 2. The loop sends into `slots` for p1 and p2 and spawns both. For p3 the buffer is full, so the loop *itself* blocks — no third goroutine exists yet. When p1 finishes, its deferred receive frees a slot, the loop unblocks and launches p3. Each goroutine writes only `ok[i]`, so `wg.Wait()` publishes all of them and the final pass rebuilds `[p2]` in part order.

## Pitfalls

- Acquiring the slot inside the goroutine: uploads stay bounded, but you have spawned a goroutine per part and lost the memory bound.
- Appending to a shared `failed` slice from the goroutines — a data race, and the order becomes completion order.
- Releasing the slot with `defer wg.Done()` only, forgetting `<-slots`: the loop wedges once the buffer fills.
- Sizing the semaphore by `len(parts)`: the code still runs, but nothing is limited.
