package webhookretry

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

var errDeliver = errors.New("subscriber returned 500")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// deliverer builds a delivery func where "ok-*" succeeds immediately,
// "dead-*" always fails, and "flaky-N" fails its first N-1 attempts.
func deliverer() func(context.Context, string) error {
	var mu sync.Mutex
	seen := map[string]int{}

	return func(_ context.Context, endpoint string) error {
		mu.Lock()
		seen[endpoint]++
		n := seen[endpoint]
		mu.Unlock()

		switch {
		case strings.HasPrefix(endpoint, "ok-"):
			return nil
		case strings.HasPrefix(endpoint, "flaky-"):
			need, err := strconv.Atoi(strings.TrimPrefix(endpoint, "flaky-"))
			if err != nil {
				return errDeliver
			}
			if n >= need {
				return nil
			}
			return errDeliver
		default:
			return errDeliver
		}
	}
}

func want(pairs ...any) []Delivery {
	out := make([]Delivery, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Delivery{Endpoint: pairs[i].(string), Attempts: pairs[i+1].(int)})
	}
	return out
}

func TestDeliverAll(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name      string
		ctx       context.Context
		endpoints []string
		limit     int
		attempts  int
		want      []Delivery
		wantErr   error
	}{
		{"first_try_wins", live, []string{"ok-a", "ok-b"}, 2, 3,
			want("ok-a", 1, "ok-b", 1), nil},
		{"retry_until_healthy", live, []string{"flaky-3"}, 1, 3,
			want("flaky-3", 3), nil},
		{"mixed_fleet", live, []string{"ok-a", "flaky-2", "ok-c"}, 2, 4,
			want("ok-a", 1, "flaky-2", 2, "ok-c", 1), nil},
		{"limit_floored", live, []string{"ok-a", "ok-b"}, 0, 2,
			want("ok-a", 1, "ok-b", 1), nil},
		{"attempts_floored", live, []string{"ok-a"}, 3, 0,
			want("ok-a", 1), nil},
		{"budget_exhausted", live, []string{"flaky-5"}, 1, 2, nil, errDeliver},
		{"dead_subscriber", live, []string{"ok-a", "dead-b"}, 2, 3, nil, errDeliver},
		{"no_subscribers", live, nil, 2, 3, nil, nil},
		{"event_abandoned", cancelled(), []string{"ok-a"}, 2, 3, nil, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DeliverAll(tc.ctx, tc.endpoints, tc.limit, tc.attempts, deliverer())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DeliverAll() error = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				if got != nil {
					t.Fatalf("DeliverAll() = %v, want nil results on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DeliverAll() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDeliverAllRespectsLimit(t *testing.T) {
	const n, limit = 150, 4

	endpoints := make([]string, n)
	for i := range endpoints {
		endpoints[i] = "ok-" + strconv.Itoa(i)
	}

	var live, peak atomic.Int64
	got, err := DeliverAll(context.Background(), endpoints, limit, 2, func(context.Context, string) error {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		live.Add(-1)
		return nil
	})
	if err != nil {
		t.Fatalf("DeliverAll() error = %v", err)
	}
	if len(got) != n {
		t.Fatalf("got %d deliveries, want %d", len(got), n)
	}
	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrency = %d, want <= %d", p, limit)
	}
}
