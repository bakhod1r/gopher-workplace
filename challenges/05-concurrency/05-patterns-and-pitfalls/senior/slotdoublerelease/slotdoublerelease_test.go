package slotdoublerelease

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errResize = errors.New("renderer rejected image")

// resize fails for any key starting with "bad".
func resize(_ int, key string) (string, error) {
	if strings.HasPrefix(key, "bad") {
		return "", errResize
	}
	return "sm:" + key, nil
}

func TestResizeImages(t *testing.T) {
	cases := []struct {
		name         string
		keys         []string
		limit        int
		want         []string
		wantRejected int
	}{
		{"two_images", []string{"a", "b"}, 2, []string{"sm:a", "sm:b"}, 0},
		{"order_preserved", []string{"z", "a", "m"}, 2, []string{"sm:z", "sm:a", "sm:m"}, 0},
		{"one_rejected", []string{"a", "bad-b", "c"}, 2, []string{"sm:a", "", "sm:c"}, 1},
		{"all_rejected", []string{"bad-a", "bad-b"}, 2, []string{"", ""}, 2},
		{"limit_floored", []string{"a", "b"}, 0, []string{"sm:a", "sm:b"}, 0},
		{"no_images", nil, 2, []string{}, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, rejected := ResizeImages(tc.keys, tc.limit, resize)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ResizeImages() = %v, want %v", got, tc.want)
			}
			if rejected != tc.wantRejected {
				t.Errorf("ResizeImages() rejected = %d, want %d", rejected, tc.wantRejected)
			}
		})
	}
}

// TestResizeImagesHoldsTheSlotLimit rejects the first few images and then
// checks how many renders run at once. The injected resize releases everybody
// as soon as more than limit of them are inside, so a pool that grows by
// itself is caught immediately rather than by luck.
func TestResizeImagesHoldsTheSlotLimit(t *testing.T) {
	const n, limit = 24, 2

	keys := make([]string, n)
	rejected := 0
	for i := range keys {
		if i < 4 {
			keys[i] = "bad-" + strconv.Itoa(i)
			rejected++
			continue
		}
		keys[i] = "img-" + strconv.Itoa(i)
	}

	gate := make(chan struct{})
	var once sync.Once
	var live, peak atomic.Int64

	got, gotRejected := ResizeImages(keys, limit, func(slot int, key string) (string, error) {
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
		return resize(slot, key)
	})

	if gotRejected != rejected {
		t.Errorf("rejected = %d, want %d", gotRejected, rejected)
	}
	if len(got) != n {
		t.Fatalf("got %d results, want %d", len(got), n)
	}
	if p := peak.Load(); p > limit {
		t.Errorf("peak concurrent renders = %d, want <= %d — a rejected image put its slot back twice", p, limit)
	}
}
