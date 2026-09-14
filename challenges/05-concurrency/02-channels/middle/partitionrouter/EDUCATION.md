# Regional Event Router

## Intuition

A router is a fan-out where the destination is chosen by the value, not by whoever is free. One goroutine owns every output, so it is also the only thing allowed to close them — and it must close *all* of them, or a regional consumer waits forever on a stream that will never produce again.

## Approach

1. Build a writable `map[string]chan Event` and a read-only `map[string]<-chan Event` over the same channels, skipping duplicate names.
2. Start one dispatcher goroutine.
3. `defer` a func that closes every writable channel.
4. `range` the input; comma-ok lookup, send when the region is known, drop otherwise.

## Solution

```go
func RouteByRegion(events <-chan Event, regions []string) map[string]<-chan Event {
	writable := make(map[string]chan Event, len(regions))
	routes := make(map[string]<-chan Event, len(regions))
	for _, r := range regions {
		if _, ok := writable[r]; ok {
			continue
		}
		ch := make(chan Event)
		writable[r] = ch
		routes[r] = ch
	}

	go func() {
		defer func() {
			for _, ch := range writable {
				close(ch)
			}
		}()

		for e := range events {
			if ch, ok := writable[e.Region]; ok {
				ch <- e
			}
		}
	}()

	return routes
}
```

## Walkthrough

`(e1,eu),(e2,us),(e3,eu)` with routes for eu and us. The dispatcher sends `e1` and blocks until the eu consumer takes it, then `e2` waits for the us consumer, then `e3` goes to eu again — each stream keeps its own order. An `ap` event finds no entry and is skipped without a send. When the input closes, the deferred loop closes both routes and both consumers' `range` loops end.

## Pitfalls

- Closing only the routes that saw traffic: an idle region's consumer hangs forever.
- Returning the writable map — consumers could then close a channel they do not own, and the dispatcher panics on its next send.
- Starting one goroutine per region reading the same input: that fans out *round-robin*, not by key, and events land in the wrong stream.
- Registering a duplicate region twice; the second channel would never receive anything and its consumer would idle to the close.
