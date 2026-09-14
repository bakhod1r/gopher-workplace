# Ledger Reconciliation Fan-In

## Intuition

Reading two feeds "at the same time" without `select` means one goroutine per feed. Once they both write into a single channel the problem stops being concurrent at all: a single consumer builds the sets, and the intersection is plain sequential code.

## Approach

1. Define a tagged value `sighting{id string, bank bool}` and a merged channel.
2. One forwarder per feed, each `range`ing its own feed and tagging what it sends.
3. A closer goroutine `wg.Wait()`s and closes the merged channel.
4. The caller `range`s the merge into two sets, intersects them, and sorts.

## Solution

```go
type sighting struct {
	id   string
	bank bool
}

func ReconcileFeeds(bank, book <-chan string) []string {
	sightings := make(chan sighting)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for id := range bank {
			sightings <- sighting{id: id, bank: true}
		}
	}()
	go func() {
		defer wg.Done()
		for id := range book {
			sightings <- sighting{id: id}
		}
	}()

	go func() {
		wg.Wait()
		close(sightings)
	}()

	onBank := make(map[string]bool)
	onBook := make(map[string]bool)
	for s := range sightings {
		if s.bank {
			onBank[s.id] = true
		} else {
			onBook[s.id] = true
		}
	}

	var matched []string
	for id := range onBank {
		if onBook[id] {
			matched = append(matched, id)
		}
	}
	sort.Strings(matched)

	return matched
}
```

## Walkthrough

The bank feed closes after `t1` while the book feed is still sending. Its forwarder's `range` ends and `wg.Done()` fires; the other keeps pushing `t1` and `t2` into the merge. When the book feed closes too, `wg.Wait()` returns, `close(sightings)` ends the caller's `range`, and the intersection of `{t1}` and `{t1,t2}` yields `[t1]`. Because the sets are maps, `t1` arriving twice changes nothing.

## Pitfalls

- Consuming `bank` fully and then `book`: correct output, but a stalled bank feed blocks a book feed that is ready to stream.
- Closing the merged channel from a forwarder: the other forwarder panics on send.
- `wg.Wait()` on the caller's goroutine before draining the merge — both forwarders block on their sends and nothing ever finishes.
- Skipping `sort.Strings`: map iteration order is deliberately randomised, so the result would differ run to run.
