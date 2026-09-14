package healthprobe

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

func TestProbeEndpoints(t *testing.T) {
	cases := []struct {
		name     string
		items    []string
		blocking bool
		wantBad  []int
	}{
		{"all_ok", items(4), false, nil},
		{"one_bad", []string{"item-0", "bad-1"}, false, []int{1}},
		{"all_bad", []string{"bad-0", "bad-1", "bad-2"}, false, []int{0, 1, 2}},
		{"empty", nil, false, nil},
		{"single", []string{"item-0"}, false, nil},
		{"must_wait_for_every_goroutine", items(8), true, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.blocking {
				got := ProbeEndpoints(tc.items, handler)
				if len(got) != len(tc.items) {
					t.Fatalf("len = %d, want %d", len(got), len(tc.items))
				}
				bad := map[int]bool{}
				for _, i := range tc.wantBad {
					bad[i] = true
				}
				for i, err := range got {
					if bad[i] != (err != nil) {
						t.Errorf("errs[%d] = %v, wantErr = %v", i, err, bad[i])
					}
				}
				return
			}

			release := make(chan struct{})
			done := make(chan []error, 1)
			go func() {
				done <- ProbeEndpoints(tc.items, func(string) error {
					<-release
					return errFailed
				})
			}()

			select {
			case <-done:
				t.Fatal("returned while every worker was still blocked: the results are not complete")
			case <-time.After(200 * time.Millisecond):
			}

			close(release)
			select {
			case got := <-done:
				for i, err := range got {
					if err == nil {
						t.Errorf("errs[%d] = nil, want the worker result", i)
					}
				}
			case <-time.After(5 * time.Second):
				t.Fatal("did not return after the workers were released")
			}
		})
	}
}
