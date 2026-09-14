package uploadsemaphore

import (
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func upload(asset string) string { return "cdn:" + asset }

func TestUploadAssets(t *testing.T) {
	cases := []struct {
		name   string
		assets []string
		limit  int
		want   []string
	}{
		{"serial", []string{"a", "b"}, 1, []string{"cdn:a", "cdn:b"}},
		{"limit_above_count", []string{"a"}, 5, []string{"cdn:a"}},
		{"unlimited", []string{"a", "b", "c"}, 0, []string{"cdn:a", "cdn:b", "cdn:c"}},
		{"negative_limit", []string{"a", "b"}, -3, []string{"cdn:a", "cdn:b"}},
		{"order_preserved", []string{"z", "a", "m"}, 2, []string{"cdn:z", "cdn:a", "cdn:m"}},
		{"empty", nil, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := UploadAssets(tc.assets, tc.limit, upload)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("UploadAssets(%v, %d) = %v, want %v", tc.assets, tc.limit, got, tc.want)
			}
		})
	}
}

// TestUploadAssetsNeverExceedsLimit pins the connection cap. The injected
// upload releases everyone as soon as limit+1 of them are inside at the same
// time, so a broken semaphore is caught immediately rather than by luck; a
// correct one simply never trips the gate.
func TestUploadAssetsNeverExceedsLimit(t *testing.T) {
	const n, limit = 6, 2

	assets := make([]string, n)
	for i := range assets {
		assets[i] = "a" + strconv.Itoa(i)
	}

	gate := make(chan struct{})
	var once sync.Once
	var live, peak atomic.Int64

	got := UploadAssets(assets, limit, func(asset string) string {
		cur := live.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		if cur > limit {
			once.Do(func() { close(gate) })
		}

		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}

		live.Add(-1)
		return upload(asset)
	})

	if len(got) != n {
		t.Fatalf("got %d URLs, want %d", len(got), n)
	}
	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrency = %d, want <= %d — the semaphore slot is released too early", p, limit)
	}
}
