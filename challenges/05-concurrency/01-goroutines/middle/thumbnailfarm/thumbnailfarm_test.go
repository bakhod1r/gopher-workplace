package thumbnailfarm

import (
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

var errCorrupt = errors.New("corrupt source image")

// renderer writes size bytes per thumbnail and refuses anything named corrupt.png.
func renderer(calls *int64) func(string, int) (int, error) {
	return func(asset string, size int) (int, error) {
		atomic.AddInt64(calls, 1)
		if asset == "corrupt.png" {
			return 0, errCorrupt
		}
		return size, nil
	}
}

func TestGenerateThumbnails(t *testing.T) {
	cases := []struct {
		name       string
		assets     []string
		sizes      []int
		wantBytes  int
		wantFailed []string
	}{
		{"one_asset_two_sizes", []string{"hero.png"}, []int{100, 200}, 300, []string{}},
		{"two_assets_one_size", []string{"a.png", "b.png"}, []int{10}, 20, []string{}},
		{"one_corrupt_asset", []string{"a.png", "corrupt.png"}, []int{10, 20}, 30,
			[]string{"corrupt.png@10", "corrupt.png@20"}},
		{"every_render_fails", []string{"corrupt.png"}, []int{5}, 0, []string{"corrupt.png@5"}},
		{"no_sizes_requested", []string{"a.png"}, nil, 0, []string{}},
		{"no_assets", nil, []int{10}, 0, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			bytes, failed := GenerateThumbnails(tc.assets, tc.sizes, renderer(&calls))
			if bytes != tc.wantBytes {
				t.Errorf("bytes = %d, want %d", bytes, tc.wantBytes)
			}
			if !reflect.DeepEqual(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v", failed, tc.wantFailed)
			}
			if want := int64(len(tc.assets) * len(tc.sizes)); calls != want {
				t.Errorf("render called %d times, want %d", calls, want)
			}
		})
	}
}
