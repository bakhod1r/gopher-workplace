# Audit Builder

## Intuition

`strings.Builder` is a growable byte buffer with a length — the same shape as the slice append in the sibling puzzle, wrapped in a type. It has no lock, and its documentation says so plainly. Two goroutines writing into it both read the current length, both write at that offset, and both store back a new length: bytes are overwritten, the total comes out short, and the log ends up with one event's text spliced into the middle of another's.

There is a second, subtler point that the fix has to respect. Even if every individual `WriteString` were made atomic, a *line* is two writes — the event and the newline. Another worker slipping between them produces a syntactically broken log. The unit that must be indivisible is the line, not the call.

The efficient shape is therefore the same one that fixes concurrent `append`: render into goroutine-local memory, and take the shared lock once per worker to splice a finished block in.

## Approach

1. Give each worker a local `strings.Builder`.
2. Render every one of its events into that local builder — no sharing, no locking, full speed.
3. Take a mutex once and append the local block to the shared builder.
4. `wg.Wait()` orders every append before the caller reads `log.String()`.

## Solution

```go
// Package auditbuilder — Gopher Workplace challenge.
package auditbuilder

import (
	"strings"
	"sync"
)

// BuildAuditLog renders one audit line per event and returns the whole log as a
// single string plus its length in bytes. The renderers run concurrently
// because the batch is large, but the log they produce must contain every line
// exactly once and nothing else.
//
// Examples:
//
//	BuildAuditLog([]string{"a"}, 1)      => "a\n", 2
//	BuildAuditLog(nil, 4)                => "", 0
//	BuildAuditLog([]string{"a"}, 0)      => "", 0
func BuildAuditLog(events []string, workers int) (string, int) {
	if len(events) == 0 || workers <= 0 {
		return "", 0
	}

	var log strings.Builder
	var mu sync.Mutex
	var wg sync.WaitGroup

	chunk := (len(events) + workers - 1) / workers
	for start := 0; start < len(events); start += chunk {
		end := start + chunk
		if end > len(events) {
			end = len(events)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			var local strings.Builder
			for _, event := range part {
				local.WriteString(event)
				local.WriteByte('\n')
			}
			mu.Lock()
			log.WriteString(local.String())
			mu.Unlock()
		}(events[start:end])
	}

	wg.Wait()
	return log.String(), log.Len()
}
```

## Walkthrough

- `single_worker` renders 500 events perfectly with the bug in place: one goroutine writing to one builder is ordinary sequential code, and that is the test the parallelising change was reviewed against.
- `TestBuildAuditLogUnderLoad` renders 100,000 events with up to 32 workers. The byte count comes back short, and the line-set comparison shows lines that are neither of the events that produced them.
- Under `-race` the detector reports concurrent writes to the builder's internal buffer immediately, with both stacks.
- After the fix each worker renders into memory nobody else can see and takes the lock exactly once. That is 32 lock acquisitions for 100,000 events instead of 200,000 — the parallelism survives the fix.
- The line order is per-worker blocks, not input order. The contract asserted here is "every event exactly once"; if the log must be ordered, collect the blocks into an indexed slice and join them after `Wait`.

## Pitfalls

- Locking around each `WriteString` call: correct for memory safety, still allows another worker's line to land between an event and its newline, and serialises every write.
- Locking around both writes of a line, which is correct but takes the mutex 100,000 times for work that batches trivially.
- Copying the builder — passing `log` by value into the goroutine, for instance. `strings.Builder` forbids copies after first use and panics with `illegal use of non-zero Builder copied by value`.
- Pre-sizing with `log.Grow(n)` and assuming reserved capacity makes concurrent writes safe. It removes reallocation, not the two writers at the same offset.
- Depending on the resulting line order once the collection is batched. Sort or index if order is part of the contract.
