# CSV Import Worker Pool

## Intuition

You do not need a dispatcher when the work already arrives on a channel. Point every worker at the same stream — the runtime hands each row to exactly one of them. What you *do* need is somebody to close the results channel, and it cannot be a worker.

## Approach

1. Clamp `workers` to at least 1 and create the `outcomes` channel.
2. Start `workers` goroutines that `range rows`, parse, and send an outcome.
3. Start a closer goroutine: `wg.Wait()` then `close(outcomes)`.
4. `range outcomes` in the caller, accumulating IDs and the rejection count, then `sort.Strings`.

## Solution

```go
type outcome struct {
	id string
	ok bool
}

func ImportRows(rows <-chan string, workers int, parse func(row string) (id string, ok bool)) (imported []string, rejected int) {
	if workers < 1 {
		workers = 1
	}

	outcomes := make(chan outcome)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for row := range rows {
				id, ok := parse(row)
				outcomes <- outcome{id: id, ok: ok}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(outcomes)
	}()

	for o := range outcomes {
		if o.ok {
			imported = append(imported, o.id)
			continue
		}
		rejected++
	}
	sort.Strings(imported)

	return imported, rejected
}
```

## Walkthrough

Four workers all block on `range rows`. Each row that arrives wakes exactly one of them — no row is parsed twice and none is skipped. Every worker then blocks on `outcomes <- ...` until the caller's `range` takes it, which is what keeps memory flat on a huge upload. When the uploader closes `rows`, all four `range` loops end, `wg.Wait()` returns, `outcomes` closes, and the caller falls out of its loop and sorts.

## Pitfalls

- Closing `outcomes` in a worker — the remaining workers panic with "send on closed channel".
- `wg.Wait()` before the collection loop: every worker is blocked sending, so the wait never returns.
- Collecting into a shared slice from the workers: a data race, and unsorted output on top.
- Returning the natural completion order and calling it "close enough" — it changes between runs and makes the report untestable.
