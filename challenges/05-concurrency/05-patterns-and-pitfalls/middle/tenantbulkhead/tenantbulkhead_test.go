package tenantbulkhead

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errExport = errors.New("export failed")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// export fails for any report whose name starts with "bad".
func export(_ context.Context, j ExportJob) (string, error) {
	if strings.HasPrefix(j.Report, "bad") {
		return "", errExport
	}
	return j.Tenant + "/" + j.Report, nil
}

func jobs(pairs ...string) []ExportJob {
	out := make([]ExportJob, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, ExportJob{Tenant: pairs[i], Report: pairs[i+1]})
	}
	return out
}

func TestRunExports(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name      string
		ctx       context.Context
		jobs      []ExportJob
		perTenant int
		want      []string
		wantErr   error
	}{
		{"two_tenants", live, jobs("acme", "sales", "globex", "tax"), 2,
			[]string{"acme/sales", "globex/tax"}, nil},
		{"same_tenant_serialised", live, jobs("acme", "a", "acme", "b", "acme", "c"), 1,
			[]string{"acme/a", "acme/b", "acme/c"}, nil},
		{"interleaved_tenants", live, jobs("a", "r1", "b", "r2", "a", "r3", "b", "r4"), 2,
			[]string{"a/r1", "b/r2", "a/r3", "b/r4"}, nil},
		{"per_tenant_floored", live, jobs("acme", "x", "acme", "y"), 0,
			[]string{"acme/x", "acme/y"}, nil},
		{"single_job", live, jobs("solo", "only"), 3, []string{"solo/only"}, nil},
		{"failed_export", live, jobs("acme", "ok", "globex", "bad-1"), 2, nil, errExport},
		{"nothing_queued", live, nil, 2, nil, nil},
		{"tenant_disconnected", cancelled(), jobs("acme", "x"), 2, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RunExports(tc.ctx, tc.jobs, tc.perTenant, export)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunExports() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("RunExports() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RunExports() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRunExportsIsolatesTenants(t *testing.T) {
	const perTenant = 3
	tenants := []string{"acme", "globex", "initech"}

	var queue []ExportJob
	for i := 0; i < 90; i++ {
		queue = append(queue, ExportJob{
			Tenant: tenants[i%len(tenants)],
			Report: "r" + strconv.Itoa(i),
		})
	}

	live := map[string]*atomic.Int64{}
	peak := map[string]*atomic.Int64{}
	for _, tn := range tenants {
		live[tn] = &atomic.Int64{}
		peak[tn] = &atomic.Int64{}
	}

	got, err := RunExports(context.Background(), queue, perTenant, func(ctx context.Context, j ExportJob) (string, error) {
		cur := live[j.Tenant].Add(1)
		for {
			old := peak[j.Tenant].Load()
			if cur <= old || peak[j.Tenant].CompareAndSwap(old, cur) {
				break
			}
		}
		live[j.Tenant].Add(-1)
		return export(ctx, j)
	})
	if err != nil {
		t.Fatalf("RunExports() error = %v", err)
	}
	if len(got) != len(queue) {
		t.Fatalf("got %d receipts, want %d", len(got), len(queue))
	}
	for _, tn := range tenants {
		if p := peak[tn].Load(); p > perTenant {
			t.Errorf("tenant %q peaked at %d concurrent exports, want <= %d", tn, p, perTenant)
		}
	}
}
