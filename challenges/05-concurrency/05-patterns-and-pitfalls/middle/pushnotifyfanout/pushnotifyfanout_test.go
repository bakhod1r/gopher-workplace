package pushnotifyfanout

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errGone = errors.New("device token no longer registered")

// push rejects any token starting with "gone".
func push(token string) error {
	if strings.HasPrefix(token, "gone") {
		return errGone
	}
	return nil
}

func TestFanOutPush(t *testing.T) {
	cases := []struct {
		name   string
		tokens []string
		limit  int
		want   PushReport
	}{
		{"one_of_each", []string{"ok-a", "gone-b"}, 2,
			PushReport{Delivered: []string{"ok-a"}, Failed: []string{"gone-b"}}},
		{"all_delivered", []string{"ok-b", "ok-a"}, 5,
			PushReport{Delivered: []string{"ok-a", "ok-b"}, Failed: []string{}}},
		{"all_stale", []string{"gone-b", "gone-a"}, 2,
			PushReport{Delivered: []string{}, Failed: []string{"gone-a", "gone-b"}}},
		{"limit_floored", []string{"ok-a", "ok-b"}, 0,
			PushReport{Delivered: []string{"ok-a", "ok-b"}, Failed: []string{}}},
		{"no_devices", nil, 3,
			PushReport{Delivered: []string{}, Failed: []string{}}},
		{"single_device", []string{"ok-solo"}, 1,
			PushReport{Delivered: []string{"ok-solo"}, Failed: []string{}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := FanOutPush(tc.tokens, tc.limit, push)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("FanOutPush() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFanOutPushReachesEveryDevice(t *testing.T) {
	const n = 600
	tokens := make([]string, 0, n)
	for i := 0; i < n; i++ {
		if i%5 == 0 {
			tokens = append(tokens, "gone-"+strconv.Itoa(i))
			continue
		}
		tokens = append(tokens, "ok-"+strconv.Itoa(i))
	}

	var calls atomic.Int64
	got := FanOutPush(tokens, 8, func(tok string) error {
		calls.Add(1)
		return push(tok)
	})

	if calls.Load() != int64(n) {
		t.Errorf("push called %d times, want %d — a rejection must not stop the broadcast", calls.Load(), n)
	}
	if total := len(got.Delivered) + len(got.Failed); total != n {
		t.Fatalf("report covers %d tokens, want %d", total, n)
	}
	if len(got.Failed) != n/5 {
		t.Errorf("failed = %d, want %d", len(got.Failed), n/5)
	}
	for i := 1; i < len(got.Delivered); i++ {
		if got.Delivered[i-1] > got.Delivered[i] {
			t.Fatalf("delivered not sorted: %q before %q", got.Delivered[i-1], got.Delivered[i])
		}
	}
}

func TestFanOutPushRespectsLimit(t *testing.T) {
	const n, limit = 400, 6
	tokens := make([]string, n)
	for i := range tokens {
		tokens[i] = "ok-" + strconv.Itoa(i)
	}

	var live, peak atomic.Int64
	FanOutPush(tokens, limit, func(string) error {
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

	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrency = %d, want <= %d", p, limit)
	}
}
