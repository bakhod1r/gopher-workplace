# One Deadline Released, the Rest Leaked

## Intuition

Collecting cancel funcs is not releasing them. A `WithTimeout` context stays registered on its parent, holding a live runtime timer, until its cancel is *called* — and a slice of cancel funcs that nothing ever drains is just a tidy record of the leak. One reload, thousands of live timers waiting out their deadlines.

## Approach

1. Declare the context and its cancel inside the loop body with `:=`, so each iteration owns its own pair.
2. Call `cancel()` immediately after the lookup returns — before inspecting the error.
3. Return the addresses gathered so far along with any lookup error.
4. No `defer` is involved: the resource's scope is the iteration, not the function.

## Solution

```go
// Package resolverpool — Gopher Workplace challenge.
package resolverpool

import (
	"context"
	"time"
)

// Lookup resolves one hostname against the resolver pool.
type Lookup func(ctx context.Context, host string) (string, error)

// ResolveHosts resolves a list of upstream hostnames one at a time. Each
// lookup gets its own perLookup deadline so a black-holed resolver cannot stall
// the whole reload, and each of those deadlines must be released as soon as its
// lookup is over — a reload runs over thousands of hosts.
//
// Examples:
//
//	ResolveHosts(ctx, 3 hosts, time.Second, ok resolver)   => 3 addresses, nil
//	ResolveHosts(ctx, nil, time.Second, ok resolver)       => no addresses, nil
//	ResolveHosts(ctx, 3 hosts, time.Second, resolver down) => addresses so far, errNXDomain
func ResolveHosts(ctx context.Context, hosts []string, perLookup time.Duration, lookup Lookup) ([]string, error) {
	addrs := make([]string, 0, len(hosts))

	for _, host := range hosts {
		lookupCtx, cancel := context.WithTimeout(ctx, perLookup)
		addr, err := lookup(lookupCtx, host)
		cancel()
		if err != nil {
			return addrs, err
		}
		addrs = append(addrs, addr)
	}

	return addrs, nil
}
```

## Walkthrough

- `three_hosts` resolves three names. The defective version appends all three cancel funcs to `pending` and never calls any of them.
- The test kept every lookup context and waits for each to finish; none of them ever does, and the bounded wait reports the leak.
- Declaring the pair inside the loop and calling `cancel()` after each lookup finishes all three.
- `third_host_missing` returns early, and each context created before the failure was already released.

## Pitfalls

- The defect: each `cancel` is appended to a slice nothing ever drains, so every lookup context leaks. Fix: call `cancel()` right after the lookup returns.
- `defer cancel()` in a loop body — every timer then survives until the function returns.
- Cancelling before reading the lookup's result when the result is itself streamed from that context.
- Assuming an expiring deadline makes cleanup unnecessary: it does, eventually, which is exactly the leak's shape.
