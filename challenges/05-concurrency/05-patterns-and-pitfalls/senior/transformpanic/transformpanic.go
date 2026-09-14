// Package transformpanic — Gopher Workplace challenge.
package transformpanic

import "sync"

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
					// CHANGE CODE BELOW THIS LINE
					defer func() {
						_ = recover()
					}()
					// CHANGE CODE ABOVE THIS LINE

					out[i] = Outcome{Record: records[i], Out: transform(records[i])}
				}()
			}
		}()
	}
	wg.Wait()

	return out
}
