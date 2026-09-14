# Audit Exporter

## Intuition

A WaitGroup counts outstanding work, and only the party that *creates* the work can count it. Once the counting is delegated to the work itself, there is a window where the work exists but the counter says zero — and `Wait` in that window returns immediately.

The window is invisible on a fast machine with a fast worker. Park the workers and it becomes a certainty.

## Approach

1. Move `wg.Add(1)` to the parent, immediately before the `go` statement.
2. Keep `defer wg.Done()` as the goroutine's first line so it fires on every exit path.
3. Leave the per-index write as is: each goroutine owns exactly one slot.
4. `wg.Wait()` after the loop now sees the full count.

## Solution

```go
// Package auditexporter — Gopher Workplace challenge.
package auditexporter

import "sync"

// ExportAuditRows hands every item to export on its own goroutine and returns one
// error slot per item, in input order. It must not return until every item has
// been processed.
//
// Examples:
//
//	ExportAuditRows([]string{"a", "b"}, ok)    => [<nil> <nil>]
//	ExportAuditRows([]string{"a", "bad"}, f)   => [<nil> errRejected]
//	ExportAuditRows(nil, ok)                   => []
func ExportAuditRows(rows []string, export func(string) error) []error {
	errs := make([]error, len(rows))
	var wg sync.WaitGroup

	run := func(i int, item string) {
		defer wg.Done()
		errs[i] = export(item)
	}

	for i, item := range rows {
		wg.Add(1)
		go run(i, item)
	}

	wg.Wait()
	return errs
}
```

## Walkthrough

- The `must_wait_for_every_goroutine` case gives every worker a function that parks on `release`, so a correct implementation *cannot* have returned.
- The test asserts no return within 200ms, then closes `release` and expects the call to complete.
- With `Add` inside the goroutine, `Wait` sees a zero counter, the call returns instantly, and the test reports it.
- `-race` flags the same defect from the other side: the caller reads `errs` while workers write it.

## Pitfalls

- `wg.Add(1)` as the goroutine's first statement — it looks tidy and is exactly the bug.
- `wg.Add(len(items))` once up front is fine, but then every path must still call `Done` exactly once.
- Calling `Done` without `defer`: an early return or a panic skips it and `Wait` blocks forever.
- Reusing a WaitGroup for a second batch before the first `Wait` returned.
