package facadeseqbug

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var errBackend = errors.New("backend unavailable")

func fast(name string) Fetcher {
	return FetcherFunc{N: name, F: func(ctx context.Context) (string, error) {
		return name + "-panel", nil
	}}
}

func failing(name string, err error) Fetcher {
	return FetcherFunc{N: name, F: func(ctx context.Context) (string, error) {
		return "", err
	}}
}

func slow(name string, d time.Duration, calls *atomic.Int64) Fetcher {
	return FetcherFunc{N: name, F: func(ctx context.Context) (string, error) {
		calls.Add(1)
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return name + "-panel", nil
	}}
}

func TestCollectReturnsEveryPanel(t *testing.T) {
	got, err := NewDashboard(fast("orders"), fast("traffic"), fast("errors")).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v, want nil", err)
	}
	for _, name := range []string{"orders", "traffic", "errors"} {
		if got[name] != name+"-panel" {
			t.Errorf("panel %q = %q, want %q", name, got[name], name+"-panel")
		}
	}
	if len(got) != 3 {
		t.Errorf("len(panels) = %d, want 3", len(got))
	}
}

func TestCollectReportsFailuresAndKeepsTheRest(t *testing.T) {
	got, err := NewDashboard(fast("orders"), failing("traffic", errBackend), fast("errors")).Collect(context.Background())
	if err == nil {
		t.Fatal("Collect() error = nil, want the traffic failure")
	}
	if !errors.Is(err, errBackend) {
		t.Errorf("errors.Is(err, errBackend) = false for %v", err)
	}
	if want := "facadeseqbug: traffic: backend unavailable"; !strings.Contains(err.Error(), want) {
		t.Errorf("Collect() error = %q, want it to contain %q", err.Error(), want)
	}
	if _, ok := got["traffic"]; ok {
		t.Error("panels contains traffic, want it absent: that backend never answered")
	}
	if len(got) != 2 {
		t.Errorf("len(panels) = %d, want the 2 backends that answered", len(got))
	}
}

func TestEveryBackendIsAskedDespiteAFailure(t *testing.T) {
	var calls atomic.Int64
	counted := FetcherFunc{N: "errors", F: func(ctx context.Context) (string, error) {
		calls.Add(1)
		return "errors-panel", nil
	}}

	if _, err := NewDashboard(failing("orders", errBackend), counted).Collect(context.Background()); err == nil {
		t.Fatal("Collect() error = nil, want the orders failure")
	}
	if calls.Load() != 1 {
		t.Errorf("the errors backend was called %d times, want 1: the panels are independent", calls.Load())
	}
}

func TestFailuresAreJoinedInFetcherOrder(t *testing.T) {
	a := errors.New("a down")
	b := errors.New("b down")

	_, err := NewDashboard(failing("alpha", a), fast("mid"), failing("beta", b)).Collect(context.Background())
	if err == nil {
		t.Fatal("Collect() error = nil, want both failures")
	}
	want := fmt.Sprintf("facadeseqbug: alpha: %v\nfacadeseqbug: beta: %v", a, b)
	if err.Error() != want {
		t.Errorf("Collect() error = %q, want %q", err.Error(), want)
	}
}

func TestEmptyDashboard(t *testing.T) {
	got, err := NewDashboard().Collect(context.Background())
	if err != nil {
		t.Errorf("Collect() error = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("panels = %v, want empty", got)
	}
}

// TestCollectCostsTheSlowestBackendNotTheSum is the graded test: eight
// independent backends, each taking 100ms, must render in about the time of one
// of them — not in eight times that.
func TestCollectCostsTheSlowestBackendNotTheSum(t *testing.T) {
	const backends = 8
	const each = 100 * time.Millisecond
	const ceiling = 300 * time.Millisecond

	var calls atomic.Int64
	fetchers := make([]Fetcher, 0, backends)
	for i := range backends {
		fetchers = append(fetchers, slow(fmt.Sprintf("panel-%d", i), each, &calls))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	got, err := NewDashboard(fetchers...).Collect(ctx)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Collect() error = %v, want nil", err)
	}
	if len(got) != backends {
		t.Fatalf("len(panels) = %d, want %d", len(got), backends)
	}
	if calls.Load() != backends {
		t.Fatalf("backends called %d times, want %d", calls.Load(), backends)
	}
	if elapsed > ceiling {
		t.Errorf("Collect() took %v for %d independent %v backends, want under %v: they are being run one after another instead of together",
			elapsed, backends, each, ceiling)
	}
}
