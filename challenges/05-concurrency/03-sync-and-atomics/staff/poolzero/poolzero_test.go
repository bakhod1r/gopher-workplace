package poolzero

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func want(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	return strings.Join(parts, ",")
}

func TestEncodeOneCall(t *testing.T) {
	cases := [][]int{nil, {7}, {1, 2, 3}, {10, 20}}

	for _, ids := range cases {
		e := NewEncoder()
		if got := e.Encode(ids); got != want(ids) {
			t.Fatalf("Encode(%v) = %q, want %q", ids, got, want(ids))
		}
	}
}

// TestReusedBufferCarriesNothingOver is the discriminator: the same encoder is
// used repeatedly, so the second call gets the first call's buffer back.
func TestReusedBufferCarriesNothingOver(t *testing.T) {
	e := NewEncoder()

	calls := [][]int{{1, 2}, {3}, {4, 5, 6}, nil, {7}}
	for _, ids := range calls {
		if got := e.Encode(ids); got != want(ids) {
			t.Fatalf("Encode(%v) = %q, want %q — the pooled buffer still held the "+
				"previous request's ids", ids, got, want(ids))
		}
	}
}

// TestConcurrentTenantsNeverSeeEachOther applies the pressure: many goroutines
// encoding their own tenant's ids through one shared pool.
func TestConcurrentTenantsNeverSeeEachOther(t *testing.T) {
	const tenants, calls = 32, 5_000

	base := runtime.NumGoroutine()

	e := NewEncoder()

	var wg sync.WaitGroup
	for tenant := 0; tenant < tenants; tenant++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids := []int{tenant, tenant * 2, tenant * 3}
			expected := want(ids)
			for i := 0; i < calls; i++ {
				if got := e.Encode(ids); got != expected {
					t.Errorf("tenant %d: Encode(%v) = %q, want %q — another request's "+
						"ids leaked through the pooled buffer", tenant, ids, got, expected)
					return
				}
			}
		}()
	}
	wg.Wait()

	settle(t, "the encoders to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
