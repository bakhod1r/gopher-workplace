package bulkheadshared

import (
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func export(j ExportJob) string { return j.Tenant + "/" + j.Report }

func jobs(pairs ...string) []ExportJob {
	out := make([]ExportJob, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, ExportJob{Tenant: pairs[i], Report: pairs[i+1]})
	}
	return out
}

func TestRunExports(t *testing.T) {
	cases := []struct {
		name        string
		jobs        []ExportJob
		globalLimit int
		perTenant   int
		want        []string
	}{
		{"two_tenants", jobs("acme", "a", "globex", "b"), 4, 2, []string{"acme/a", "globex/b"}},
		{"same_tenant", jobs("acme", "a", "acme", "b"), 4, 2, []string{"acme/a", "acme/b"}},
		{"order_preserved", jobs("a", "r1", "b", "r2", "a", "r3"), 4, 2,
			[]string{"a/r1", "b/r2", "a/r3"}},
		{"limits_floored", jobs("acme", "a"), 0, 0, []string{"acme/a"}},
		{"single_job", jobs("solo", "only"), 8, 4, []string{"solo/only"}},
		{"empty_queue", nil, 4, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RunExports(tc.jobs, tc.globalLimit, tc.perTenant, export)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RunExports() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRunExportsHoldsThePerTenantLimit queues one loud tenant. The injected
// export releases everybody as soon as more than perTenant of its jobs are
// running at once, so a bulkhead that is not really per-tenant is caught
// immediately instead of by luck.
func TestRunExportsHoldsThePerTenantLimit(t *testing.T) {
	const n, globalLimit, perTenant = 12, 6, 2

	queue := make([]ExportJob, n)
	for i := range queue {
		queue[i] = ExportJob{Tenant: "acme", Report: "r" + strconv.Itoa(i)}
	}

	gate := make(chan struct{})
	var once sync.Once
	var live, peak atomic.Int64

	got := RunExports(queue, globalLimit, perTenant, func(j ExportJob) string {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		if cur > perTenant {
			once.Do(func() { close(gate) })
		}

		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}

		live.Add(-1)
		return export(j)
	})

	if len(got) != n {
		t.Fatalf("got %d receipts, want %d", len(got), n)
	}
	if p := peak.Load(); p > perTenant {
		t.Errorf("tenant peaked at %d concurrent exports, want <= %d — the bulkhead is shared, not per-tenant", p, perTenant)
	}
}
