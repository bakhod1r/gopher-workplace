# Log Ingest Pipeline

## Intuition

A pipeline shuts down the way a row of dominoes falls: the first stage runs out of input and closes its output, which ends the second stage's `range`, which closes *its* output, and so on until the consumer's loop ends. Remove one domino and everything downstream of it waits forever.

Here the reader closes `raw`, so the parse stage's `range` ends correctly — but the parse stage never closes `parsed`, so the caller's `for rec := range parsed` has nothing to end it. The function hangs on every input, including the empty one.

## Approach

1. Give the parse stage a `defer close(parsed)` as its first statement.
2. `defer` rather than a trailing `close(parsed)`: it fires on every exit path, including a future early return or a panic in `parse`.
3. Nothing else changes — the reader already owns and closes `raw`, and the consumer already owns the result slice.

## Solution

```go
// Package ingestpipeline — Gopher Workplace challenge.
package ingestpipeline

// Record is one parsed log line on its way to the search index.
type Record struct {
	Level   string
	Message string
}

// IngestLines streams raw log lines through a three-stage pipeline — read,
// parse-and-filter, index — and returns the index IDs in input order.
//
// Examples:
//
//	IngestLines(["err disk" "info ok"], parse, index) => ["idx:disk"]
//	IngestLines(["info ok"], parse, index)            => []
//	IngestLines(nil, parse, index)                    => []
func IngestLines(lines []string, parse func(string) (Record, bool), index func(Record) string) []string {
	raw := make(chan string)
	go func() {
		defer close(raw)
		for _, line := range lines {
			raw <- line
		}
	}()

	parsed := make(chan Record)
	go func() {
		defer close(parsed)
		for line := range raw {
			rec, ok := parse(line)
			if !ok {
				continue
			}
			parsed <- rec
		}
	}()

	out := []string{}
	for rec := range parsed {
		out = append(out, index(rec))
	}
	return out
}
```

## Walkthrough

- `empty_input`: the reader closes `raw` immediately, the parse stage's `range` ends at once — and with the fix it closes `parsed`, so the consumer returns `[]string{}`. Without the fix even this trivial case hangs, which is the clue that the defect is structural rather than input-dependent.
- `nothing_matches`: every line is filtered out, so `parsed` carries no values at all. The close is the *only* thing the consumer ever receives.
- `order_preserved` and the 2 000-line stream: one goroutine per stage means values leave a channel in the order they entered, so ordering is free — no sorting, no sequence numbers.

## Pitfalls

- Closing `parsed` from the consumer to "fix the hang": the parse stage then panics sending on a closed channel.
- A trailing `close(parsed)` after the loop instead of a `defer`: correct today, silently broken the moment someone adds an early `return` to the stage.
- Buffering `parsed` to make the hang go away: it only postpones it until the buffer fills.
- Closing `raw` in the parse stage as well: a double close panics.
