package auditexporter

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

var errRejected = errors.New("item rejected")

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("item-%d", i)
	}
	return out
}

func handler(item string) error {
	if strings.Contains(item, "bad") {
		return errRejected
	}
	return nil
}

func TestExportAuditRows(t *testing.T) {
	cases := []struct {
		name     string
		items    []string
		blocking bool
		wantBad  []int
	}{
		{"all_ok", items(4), false, nil},
		{"one_bad", []string{"item-0", "bad-1", "item-2"}, false, []int{1}},
		{"all_bad", []string{"bad-0", "bad-1"}, false, []int{0, 1}},
		{"empty", nil, false, nil},
		{"single", []string{"item-0"}, false, nil},
		{"must_wait_for_every_goroutine", items(8), true, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.blocking {
				got := ExportAuditRows(tc.items, handler)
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

			// Every worker is parked until release is closed, so a correct
			// implementation cannot possibly have returned yet.
			release := make(chan struct{})
			done := make(chan []error, 1)
			go func() {
				done <- ExportAuditRows(tc.items, func(string) error {
					<-release
					return errRejected
				})
			}()

			select {
			case <-done:
				t.Fatal("returned while every worker was still blocked: Wait did not wait")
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
