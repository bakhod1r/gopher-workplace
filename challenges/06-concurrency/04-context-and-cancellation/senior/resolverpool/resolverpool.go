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

	// CHANGE CODE BELOW THIS LINE
	// per-lookup deadlines, collected here and released when the reload is done.
	var pending []context.CancelFunc

	for _, host := range hosts {
		lookupCtx, cancel := context.WithTimeout(ctx, perLookup)
		pending = append(pending, cancel)
		addr, err := lookup(lookupCtx, host)
		if err != nil {
			return addrs, err
		}
		addrs = append(addrs, addr)
	}
	// CHANGE CODE ABOVE THIS LINE

	return addrs, nil
}
