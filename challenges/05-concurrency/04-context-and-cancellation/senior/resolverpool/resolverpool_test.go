package resolverpool

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errNXDomain = errors.New("no such host")

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func hosts(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("upstream-%d.internal", i)
	}
	return out
}

// resolver answers every host, recording the context each lookup was given so
// the test can check it was released afterwards.
func resolver(failOn string, seen *[]context.Context) Lookup {
	return func(ctx context.Context, host string) (string, error) {
		*seen = append(*seen, ctx)
		if host == failOn {
			return "", errNXDomain
		}
		return "10.0.0." + host[len(host)-len("0.internal"):len(host)-len(".internal")], nil
	}
}

func released(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(waitLimit):
		return false
	}
}

func TestResolveHosts(t *testing.T) {
	cases := []struct {
		name      string
		hosts     []string
		failOn    string
		wantAddrs int
		wantErr   error
	}{
		{"single_host", hosts(1), "", 1, nil},
		{"three_hosts", hosts(3), "", 3, nil},
		{"no_hosts", nil, "", 0, nil},
		{"first_host_missing", hosts(3), "upstream-0.internal", 0, errNXDomain},
		{"third_host_missing", hosts(4), "upstream-2.internal", 2, errNXDomain},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seen []context.Context
			addrs, err := ResolveHosts(context.Background(), tc.hosts, time.Hour, resolver(tc.failOn, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ResolveHosts() error = %v, want %v", err, tc.wantErr)
			}
			if len(addrs) != tc.wantAddrs {
				t.Errorf("ResolveHosts() = %v, want %d addresses", addrs, tc.wantAddrs)
			}
			for i, lookupCtx := range seen {
				if _, ok := lookupCtx.Deadline(); !ok {
					t.Errorf("lookup %d ran without a deadline, want the per-lookup budget", i)
				}
				if !released(lookupCtx) {
					t.Fatalf("lookup %d context still alive after ResolveHosts returned — its timer leaked", i)
				}
			}
		})
	}
}
