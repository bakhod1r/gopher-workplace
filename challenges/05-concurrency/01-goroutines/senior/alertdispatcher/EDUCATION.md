# Alert Dispatcher

## Intuition

A panic does not travel up to the goroutine that started you — there is no such link. It unwinds its own stack and, finding no `recover`, takes the process with it. A dispatcher that can be killed by a single bad payload is not a dispatcher.

Every goroutine that calls injected code needs its own recovering `defer`.

## Approach

1. Register a deferred closure inside the goroutine, before the call.
2. Call `recover()` in it; on a non-nil value, write `fmt.Errorf("%s panicked: %v", item, r)` into this alert's slot.
3. Leave `defer wg.Done()` in place — it still runs while the panic unwinds.
4. The other goroutines are untouched and finish normally.

## Solution

```go
// Package alertdispatcher — Gopher Workplace challenge.
package alertdispatcher

import (
	"fmt"
	"sync"
)

// DispatchAlerts hands every item to notify on its own goroutine and returns one
// error slot per item, in input order. A single misbehaving item must not take
// the process down: a panic inside notify is reported as that item's error.
//
// Examples:
//
//	DispatchAlerts([]string{"a", "b"}, ok)      => [<nil> <nil>]
//	DispatchAlerts([]string{"bad"}, f)          => [errFailed]
//	DispatchAlerts([]string{"boom"}, panicking) => [error containing "panicked"]
func DispatchAlerts(alerts []string, notify func(string) error) []error {
	errs := make([]error, len(alerts))
	var wg sync.WaitGroup

	for i, item := range alerts {
		wg.Add(1)
		go func(i int, item string) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("%s panicked: %v", item, r)
				}
			}()
			errs[i] = notify(item)
		}(i, item)
	}

	wg.Wait()
	return errs
}
```

## Walkthrough

- `all_ok` and `one_error` pass either way: no panic, nothing to recover.
- `one_panic` sends one poisoned alert through. Unrecovered, the test binary dies with the panic trace.
- With the recovering `defer`, that slot holds an error mentioning `panicked`, and the neighbouring alert still report their real results.
- `panic_and_error` shows the two failure kinds coexisting: one recovered panic, one ordinary error.

## Pitfalls

- Wrapping the call site in the parent with `defer recover()` — it never sees a child goroutine's panic.
- Calling `recover()` outside a deferred function, where it always returns nil.
- Recovering and then dropping the value, leaving a silent nil error for a alert that never ran.
- Recovering around genuinely unrecoverable state; a recovered panic should be reported, not ignored.
