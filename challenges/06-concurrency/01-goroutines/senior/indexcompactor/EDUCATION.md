# Index Compactor

## Intuition

A panic does not travel up to the goroutine that started you — there is no such link. It unwinds its own stack and, finding no `recover`, takes the process with it. A dispatcher that can be killed by a single bad payload is not a dispatcher.

Every goroutine that calls injected code needs its own recovering `defer`.

## Approach

1. Register a deferred closure inside the goroutine, before the call.
2. Call `recover()` in it; on a non-nil value, write `fmt.Errorf("%s panicked: %v", item, r)` into this segment's slot.
3. Leave `defer wg.Done()` in place — it still runs while the panic unwinds.
4. The other goroutines are untouched and finish normally.

## Solution

```go
// Package indexcompactor — Gopher Workplace challenge.
package indexcompactor

import (
	"fmt"
	"sync"
)

// CompactSegments hands every item to compact on its own goroutine and returns one
// error slot per item, in input order. A single misbehaving item must not take
// the process down: a panic inside compact is reported as that item's error.
//
// Examples:
//
//	CompactSegments([]string{"a", "b"}, ok)      => [<nil> <nil>]
//	CompactSegments([]string{"bad"}, f)          => [errFailed]
//	CompactSegments([]string{"boom"}, panicking) => [error containing "panicked"]
func CompactSegments(segments []string, compact func(string) error) []error {
	errs := make([]error, len(segments))
	var wg sync.WaitGroup

	for i, item := range segments {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("%s panicked: %v", item, r)
				}
			}()
			errs[i] = compact(item)
		}(i, item)
	}

	wg.Wait()
	return errs
}
```

## Walkthrough

- `all_ok` and `one_error` pass either way: no panic, nothing to recover.
- `one_panic` sends one poisoned segment through. Unrecovered, the test binary dies with the panic trace.
- With the recovering `defer`, that slot holds an error mentioning `panicked`, and the neighbouring segment still report their real results.
- `panic_and_error` shows the two failure kinds coexisting: one recovered panic, one ordinary error.

## Pitfalls

- Wrapping the call site in the parent with `defer recover()` — it never sees a child goroutine's panic.
- Calling `recover()` outside a deferred function, where it always returns nil.
- Recovering and then dropping the value, leaving a silent nil error for a segment that never ran.
- Recovering around genuinely unrecoverable state; a recovered panic should be reported, not ignored.
