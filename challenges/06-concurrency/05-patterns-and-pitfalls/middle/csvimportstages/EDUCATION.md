# CSV Contact Import Pipeline

## Intuition

A pipeline where each stage is exactly one goroutine is automatically order-preserving: values enter a channel in order and leave it in order. That is a much cheaper guarantee than sorting a worker pool's output, and it is the reason import jobs are usually staged rather than fanned out.

The hard part is shutdown. Three goroutines chained by unbuffered channels will deadlock the moment one of them stops reading, so every send must be paired with a cancellation case, and the consumer must drain what is left in flight.

## Approach

1. Guard the finished context and the empty upload; derive a cancellable context with `defer cancel()`.
2. Stage 1 — reader: send `{n, raw}` on `raw`, `select`ing on `runCtx.Done()`; `defer close(raw)`.
3. Stage 2 — parser: `for it := range raw`, call `parse`; on error record it and return; otherwise send the `Contact` on `rows` with the same cancel-aware `select`; `defer close(rows)`.
4. Stage 3 — insert, on the caller's goroutine: `for c := range rows`, appending IDs; `break` on error.
5. Drain `rows`, then return the first error or the collected IDs.

## Solution

```go
func ImportContacts(ctx context.Context, lines []string, parse func(line int, raw string) (Contact, error), insert func(context.Context, Contact) (string, error)) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var mu sync.Mutex
	var firstErr error
	fail := func(err error) {
		mu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel()
		}
		mu.Unlock()
	}

	type source struct {
		line int
		raw  string
	}

	rawRows := make(chan source)
	go func() {
		defer close(rawRows)
		for i, raw := range lines {
			select {
			case rawRows <- source{line: i + 1, raw: raw}:
			case <-runCtx.Done():
				return
			}
		}
	}()

	parsed := make(chan Contact)
	go func() {
		defer close(parsed)
		for s := range rawRows {
			c, err := parse(s.line, s.raw)
			if err != nil {
				fail(err)
				return
			}
			select {
			case parsed <- c:
			case <-runCtx.Done():
				return
			}
		}
	}()

	out := make([]string, 0, len(lines))
	for c := range parsed {
		id, err := insert(runCtx, c)
		if err != nil {
			fail(err)
			break
		}
		out = append(out, id)
	}
	for range parsed {
	}

	mu.Lock()
	err := firstErr
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
```

## Walkthrough

For a 400-line file whose second row is malformed, the reader has at most one row buffered in flight, so by the time the parser rejects line 2 the reader has read no more than line 3. `fail` cancels, the parser returns and closes `parsed`, the reader's `select` takes the `Done` arm and closes `rawRows`, and the caller's `range` ends. That is why the test can assert `parse` was called at most three times.

On the happy path the three goroutines run concurrently — reading, parsing, and inserting different rows at the same moment — yet the IDs are appended by a single goroutine in receive order, so file order is preserved exactly.

## Pitfalls

- A bare `parsed <- c` in the parse stage: after the consumer breaks out, the parser blocks forever and the goroutine leaks.
- Skipping the `for range parsed {}` drain: same leak, one stage further along.
- Returning `runCtx.Err()` rather than the recorded `firstErr`: the caller gets `context.Canceled` and never sees which row was malformed.
- Fanning the parse stage out to a worker pool "for speed": the IDs then come back in scheduler order and the file-order guarantee is gone.
