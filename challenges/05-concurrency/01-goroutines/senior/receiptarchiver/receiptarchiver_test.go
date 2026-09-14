package receiptarchiver

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

var errFailed = errors.New("item failed")

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("item-%d", i)
	}
	return out
}

func handler(item string) error {
	if strings.Contains(item, "bad") {
		return errFailed
	}
	return nil
}

type result struct {
	done int
	err  error
}

// call runs the function under test and fails the test if it has not returned
// within the bounded window instead of hanging until the test binary is killed.
func call(t *testing.T, in []string) result {
	t.Helper()
	out := make(chan result, 1)
	go func() {
		n, err := ArchiveReceipts(in, handler)
		out <- result{done: n, err: err}
	}()
	select {
	case r := <-out:
		return r
	case <-time.After(2 * time.Second):
		t.Fatal("did not return: Wait is blocked, a goroutine never signalled it finished")
		return result{}
	}
}

func TestArchiveReceipts(t *testing.T) {
	cases := []struct {
		name     string
		items    []string
		wantDone int
		wantErr  bool
	}{
		{"all_ok", items(4), 4, false},
		{"empty", nil, 0, false},
		{"single_ok", []string{"item-0"}, 1, false},
		{"one_failure", []string{"item-0", "bad-1", "item-2"}, 2, true},
		{"all_failures", []string{"bad-0", "bad-1"}, 0, true},
		{"failure_last", append(items(3), "bad-3"), 3, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, tc.items)
			if got.done != tc.wantDone {
				t.Errorf("done = %d, want %d", got.done, tc.wantDone)
			}
			if tc.wantErr && !errors.Is(got.err, errFailed) {
				t.Errorf("err = %v, want errFailed", got.err)
			}
			if !tc.wantErr && got.err != nil {
				t.Errorf("err = %v, want nil", got.err)
			}
		})
	}
}
