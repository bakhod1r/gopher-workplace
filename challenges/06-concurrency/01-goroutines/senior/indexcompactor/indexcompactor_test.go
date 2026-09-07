package indexcompactor

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

var errFailed = errors.New("item failed")

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("item-%d", i)
	}
	return out
}

// handler fails on "bad" items and panics on "boom" items, the way a real
// dependency panics on a malformed payload.
func handler(item string) error {
	switch {
	case strings.Contains(item, "boom"):
		panic("malformed payload: " + item)
	case strings.Contains(item, "bad"):
		return errFailed
	}
	return nil
}

func TestCompactSegments(t *testing.T) {
	cases := []struct {
		name      string
		items     []string
		wantErrAt []int
		wantPanic []int
	}{
		{"all_ok", items(4), nil, nil},
		{"empty", nil, nil, nil},
		{"one_error", []string{"item-0", "bad-1"}, []int{1}, nil},
		{"one_panic", []string{"item-0", "boom-1", "item-2"}, []int{1}, []int{1}},
		{"panic_first", []string{"boom-0", "item-1"}, []int{0}, []int{0}},
		{"panic_and_error", []string{"boom-0", "bad-1", "item-2"}, []int{0, 1}, []int{0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompactSegments(tc.items, handler)
			if len(got) != len(tc.items) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.items))
			}
			bad := map[int]bool{}
			for _, i := range tc.wantErrAt {
				bad[i] = true
			}
			for i, err := range got {
				if bad[i] != (err != nil) {
					t.Errorf("errs[%d] = %v, wantErr = %v", i, err, bad[i])
				}
			}
			for _, i := range tc.wantPanic {
				if got[i] == nil || !strings.Contains(got[i].Error(), "panicked") {
					t.Errorf("errs[%d] = %v, want an error reporting the panic", i, got[i])
				}
			}
		})
	}
}
