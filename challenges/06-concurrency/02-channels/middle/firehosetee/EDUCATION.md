# Event Firehose Tee

## Intuition

The naive tee — send left, then send right — encodes an order that the consumers never agreed to. If the right-hand consumer happens to read first, both sides sit waiting. `select` with two *send* arms removes the assumption: the runtime delivers to whichever consumer is actually ready, and nil-ing the used arm guarantees the other still gets its copy.

## Approach

1. Create the two output channels; one goroutine owns both, so `defer` both closes.
2. `range` the input.
3. Per event, take local copies `a, l := toArchive, toLive`.
4. Loop until both are nil, `select`ing over the two sends and nil-ing whichever succeeded.

## Solution

```go
func TeeStream(in <-chan string) (archive, live <-chan string) {
	toArchive := make(chan string)
	toLive := make(chan string)

	go func() {
		defer close(toArchive)
		defer close(toLive)

		for event := range in {
			a, l := toArchive, toLive
			for a != nil || l != nil {
				select {
				case a <- event:
					a = nil
				case l <- event:
					l = nil
				}
			}
		}
	}()

	return toArchive, toLive
}
```

## Walkthrough

`e1` arrives with both consumers idle. Suppose the dashboard reads first: the `l` arm fires and `l` becomes nil, so the second iteration offers only `a`. The tee waits there until the archiver catches up, which is what keeps the two streams from drifting apart by more than one event. Once both are nil the inner loop ends and `e2` is fetched. On close, both deferred closes run and both consumers' `range` loops finish.

## Pitfalls

- Two sequential sends: correct whenever the archiver reads first, deadlocked the moment it does not.
- Nil-ing `toArchive` itself instead of the local `a` — the first event works and every later one panics or silently skips a side.
- A `select` without the outer `for`: only one of the two consumers gets each event.
- Buffering the outputs to dodge the ordering problem, which lets one consumer run arbitrarily far ahead and grows memory without bound.
