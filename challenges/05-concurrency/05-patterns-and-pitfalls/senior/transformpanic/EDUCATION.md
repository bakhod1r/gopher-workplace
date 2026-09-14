# Third-Party Transform Pipeline

## Intuition

`recover()` returns the value that was passed to `panic`. Assigning it to `_` keeps the process alive and throws away the only record of what went wrong — the outcome slot stays at its zero value, so the caller sees an empty record with no error, which reads as "nothing to do here".

Worse, the record's identity is lost too: the panic fires inside the composite literal, so `out[i]` is never assigned at all.

## Approach

1. Capture the recovered value: `if r := recover(); r != nil { … }`.
2. Write the failing record's outcome from inside the handler: the `Record` field plus an `Err` built with `fmt.Errorf`, mentioning that the transform panicked.
3. Leave `Out` empty — there is no output.
4. The successful path is unchanged, and each index still has exactly one writer, so no lock is needed.

## Solution

```go
// Package transformpanic — Gopher Workplace challenge.
package transformpanic

import (
	"fmt"
	"sync"
)

// Outcome is what the pipeline produced for one record. Err is nil on success,
// and Out is empty when Err is set.
type Outcome struct {
	Record string
	Out    string
	Err    error
}

// TransformAll runs every record through a customer-supplied transform on a
// pool of workers and reports one outcome per record, in input order.
//
// Transforms are third-party code: one of them panicking must not take the
// process down, and must not silently disappear either — the record's outcome
// has to say what happened.
//
// Examples:
//
//	TransformAll(["a"], 2, up)        => [{a A <nil>}]
//	TransformAll(["boom"], 2, up)     => [{boom "" error mentioning panicked}]
//	TransformAll(nil, 2, up)          => []
func TransformAll(records []string, workers int, transform func(string) string) []Outcome {
	if len(records) == 0 {
		return []Outcome{}
	}
	if workers < 1 {
		workers = 1
	}

	out := make([]Outcome, len(records))

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range records {
			jobs <- i
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				func() {
					defer func() {
						if r := recover(); r != nil {
							out[i] = Outcome{
								Record: records[i],
								Err:    fmt.Errorf("transform panicked: %v", r),
							}
						}
					}()

					out[i] = Outcome{Record: records[i], Out: transform(records[i])}
				}()
			}
		}()
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- `all_good` and `order_preserved` pass in both versions: with no panic there is nothing to recover, and the discarded value never existed.
- `TestTransformAllReportsPanics` is the contract. The broken version returns `{"" "" <nil>}` for the failing record — no record name, no output, no error — and the neighbours are fine, which makes it look like a data problem rather than a swallowed crash.
- `TestTransformAllSurvivesManyPanics` checks the scale version: 75 panics out of 300 records, every outcome still in input order with its own record name.
- The inner `func(){}()` wrapper matters: it scopes the `defer` to a single record rather than to the whole worker, so the worker keeps pulling jobs after a panic instead of unwinding.

## Pitfalls

- Recovering in the caller: a parent goroutine cannot recover a child's panic — the process dies.
- Recovering at the top of the worker goroutine rather than per record: the first panic ends that worker, and the remaining jobs are handled by whoever is left, or not at all.
- Logging the recovered value instead of returning it: the pipeline reports success for a record that never transformed.
- Recovering around code that has corrupted shared state: a recovered panic should be reported and the unit abandoned, not treated as business as usual.
