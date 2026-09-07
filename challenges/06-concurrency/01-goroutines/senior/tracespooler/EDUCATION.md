# Trace Spooler

## Intuition

A fan-out is a promise: for every goroutine started, somebody will take its value. The collector here breaks that promise the moment a collector fails — it returns, and the receivers stop. The producers do not know that. They sit on an unbuffered send until the process exits.

The fix is not to keep receiving; it is to make the send never block in the first place.

## Approach

1. Count the sends: exactly one per collector, so at most `len(items)` values ever exist.
2. Give the channel that much buffer, so every producer can deposit its value and exit whether or not anybody reads it.
3. Leave the collector alone — aborting on the first error is the intended behaviour.
4. The buffered values are garbage-collected with the channel once the last reference goes away.

## Solution

```go
// Package tracespooler — Gopher Workplace challenge.
package tracespooler

// SpoolSpans runs export against every target concurrently and collects the
// readings into a map keyed by target. The first failing target aborts the
// whole run: the error is returned and the partial map is dropped.
//
// Examples:
//
//	SpoolSpans([]string{"a", "b"}, ok)   => map[a:ok-a b:ok-b], nil
//	SpoolSpans([]string{"a", "bad"}, f)  => nil, errUnreachable
//	SpoolSpans(nil, ok)                  => map[], nil
func SpoolSpans(collectors []string, export func(string) (string, error)) (map[string]string, error) {
	type reading struct {
		target string
		value  string
		err    error
	}

	readings := make(chan reading, len(collectors))

	for _, target := range collectors {
		go func(target string) {
			value, err := export(target)
			readings <- reading{target: target, value: value, err: err}
		}(target)
	}

	out := make(map[string]string, len(collectors))
	for range collectors {
		r := <-readings
		if r.err != nil {
			return nil, r.err
		}
		out[r.target] = r.value
	}
	return out, nil
}
```

## Walkthrough

- `all_ok` receives every reading and the map is complete; nothing leaks either way, which is why the bug hides in the happy path.
- `first_fails` returns after one receive with 32 producers still holding a value. With the unbuffered channel all 32 park on the send.
- The test snapshots `runtime.NumGoroutine()` before the call and polls for it to come back down; it reports the leak rather than hanging.
- With a buffer of `len(items)` the same abort leaves 32 values sitting in a channel that is then dropped — no goroutine survives.

## Pitfalls

- Draining the rest of the channel after the error "to be safe" — correct, but it makes the caller wait for work whose result is being thrown away.
- Buffering by a fixed constant instead of `len(items)`: the leak comes straight back for a larger input.
- Assuming a goroutine blocked forever is cheap. It pins its stack and everything the closure captured.
- Testing only the success path, where the leak cannot appear.
